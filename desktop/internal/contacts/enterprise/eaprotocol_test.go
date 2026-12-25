package enterprise

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/aes"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func eaMockRequestLen(account, password string) int {
	cipherLen := len(password)
	if rem := cipherLen % 16; rem != 0 {
		cipherLen += 16 - rem
	}
	return 13 + len(account) + 1 + cipherLen + 3 + 32
}

func eaCompress(t *testing.T, xml []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.DefaultCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Write(xml); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// runEAMock 按 263EA 协议应答一次完整会话；loginReply 非 "2" 时只回登录响应。
func runEAMock(t *testing.T, email, password string, xml []byte, loginReply string, corruptDigest bool) (string, <-chan error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	payload := eaCompress(t, xml)
	sum := md5.Sum(xml)
	digest := hex.EncodeToString(sum[:])
	if corruptDigest {
		digest = strings.Repeat("0", 32)
	}
	reqLen := eaMockRequestLen(email, password)
	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err
			return
		}
		defer conn.Close()
		done <- func() error {
			block, _ := aes.NewCipher([]byte(eaProtocolKey))
			want := []byte(password)
			if rem := len(want) % 16; rem != 0 {
				want = append(want, make([]byte, 16-rem)...)
			}
			readReq := func(kind string) error {
				buf := make([]byte, reqLen)
				if _, err := io.ReadFull(conn, buf); err != nil {
					return err
				}
				if !bytes.HasPrefix(buf, []byte("263EAP"+kind+"|"+email+"|")) || !bytes.HasSuffix(buf, []byte("|2|"+eaZeroCode)) {
					return fmt.Errorf("请求 %s 格式不符", kind)
				}
				cipherPart := buf[13+len(email)+1 : len(buf)-3-32]
				plain := make([]byte, len(cipherPart))
				for i := 0; i < len(cipherPart); i += 16 {
					block.Decrypt(plain[i:i+16], cipherPart[i:i+16])
				}
				if !bytes.Equal(plain, want) {
					return fmt.Errorf("请求 %s 口令密文不符", kind)
				}
				return nil
			}
			if err := readReq("110101"); err != nil {
				return err
			}
			if _, err := conn.Write([]byte(loginReply)); err != nil || loginReply != "2" {
				return err
			}
			if err := readReq("110103"); err != nil {
				return err
			}
			if _, err := conn.Write([]byte(strconv.Itoa(len(payload)))); err != nil {
				return err
			}
			if err := readReq("110102"); err != nil {
				return err
			}
			_, err := conn.Write(append([]byte(digest+"|"), payload...))
			return err
		}()
	}()
	return ln.Addr().String(), done
}

func TestEACipherVector(t *testing.T) {
	// 与 263EA 客户端协议一致：AES-128-ECB，口令零填充到 16 字节倍数。
	got, err := eaCipher("secret-pass")
	if err != nil || hex.EncodeToString(got) != "31d1f885b7e70da57b6b053bafb938e6" {
		t.Fatal("口令密文与协议向量不一致", err)
	}
}

func TestEAAccountProtocolFetch(t *testing.T) {
	const email, password = "one@example.test", "secret-pass"
	addr, done := runEAMock(t, email, password, []byte(vendorXMLSample), "2", false)
	preview, err := FetchEADirectory(context.Background(), addr, email, password)
	if err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	if len(preview.Members) != 2 {
		t.Fatal("账号同步预览异常")
	}
	if preview.Members[0].Department != "公司 / 领导层 · 公司 / 研发部" || preview.Members[1].Email != "lin@example.test" {
		t.Fatal("成员解析错误", preview.Members)
	}
}

func TestEAAccountProtocolGB18030(t *testing.T) {
	// 协议下发的 XML 为 GB18030 字节，需解码后解析。
	encoded, err := simplifiedchinese.GB18030.NewEncoder().String(vendorXMLSample)
	if err != nil {
		t.Fatal(err)
	}
	const email, password = "one@example.test", "secret-pass"
	addr, done := runEAMock(t, email, password, []byte(encoded), "2", false)
	preview, err := FetchEADirectory(context.Background(), addr, email, password)
	if err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	if len(preview.Members) != 2 || preview.Members[0].Department != "公司 / 领导层 · 公司 / 研发部" {
		t.Fatal("GB18030 目录解析错误", preview.Members)
	}
}

func TestEAAccountProtocolErrors(t *testing.T) {
	const email, password = "one@example.test", "secret-pass"
	ctx := context.Background()
	for _, reply := range []struct {
		login string
		want  error
	}{
		{"-2", ErrEAAuth},
		{"-1", ErrEAService},
		{"3", ErrEAService},
	} {
		addr, done := runEAMock(t, email, password, []byte(vendorXMLSample), reply.login, false)
		if _, err := FetchEADirectory(ctx, addr, email, password); !errors.Is(err, reply.want) {
			t.Fatal("登录响应错误处理不符", reply.login, err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	addr, done := runEAMock(t, email, password, []byte(vendorXMLSample), "2", true)
	if _, err := FetchEADirectory(ctx, addr, email, password); !errors.Is(err, ErrEAService) {
		t.Fatal("md5 不符未拦截", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := FetchEADirectory(ctx, "127.0.0.1:1", "bad-email", password); !errors.Is(err, ErrEAAccount) {
		t.Fatal("无效账号未拦截", err)
	}
	if _, err := FetchEADirectory(ctx, "127.0.0.1:1", email, ""); !errors.Is(err, ErrEAAccount) {
		t.Fatal("空密码未拦截", err)
	}
	if _, err := FetchEADirectory(ctx, "127.0.0.1:1", email, password); !errors.Is(err, ErrSource) {
		t.Fatal("连接失败未提示", err)
	}
}
