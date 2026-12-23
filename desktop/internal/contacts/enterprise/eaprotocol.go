package enterprise

import (
	"context"
	"crypto/aes"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/sysproxy"
)

// 263EA 客户端登录协议使用的固定 AES-128 口令与报文头。
const (
	eaProtocolKey    = "263eap_;!&Dd$#sk"
	eaRequestPrefix  = "263EAP"
	eaReplyIdleGrace = 250 * time.Millisecond
	eaZeroCode       = "00000000000000000000000000000000"
)

var (
	ErrEAAccount = apperr.New("ERR_DIRECTORY_EA_ACCOUNT", "请在账户设置中更新邮箱授权。")
	ErrEAAuth    = apperr.New("ERR_DIRECTORY_EA_AUTH", "263 企业邮箱账号或密码错误，请在账户设置中更新后重试。")
	ErrEAService = apperr.New("ERR_DIRECTORY_EA_SERVICE", "263 企业通讯录服务返回异常，请稍后重试。")
)

func eaCipher(password string) ([]byte, error) {
	if password == "" || len(password) > 128 {
		return nil, ErrEAAccount
	}
	block, err := aes.NewCipher([]byte(eaProtocolKey))
	if err != nil {
		return nil, ErrEAService
	}
	plain := []byte(password)
	if rem := len(plain) % aes.BlockSize; rem != 0 {
		plain = append(plain, make([]byte, aes.BlockSize-rem)...)
	}
	out := make([]byte, len(plain))
	for i := 0; i < len(plain); i += aes.BlockSize {
		block.Encrypt(out[i:i+aes.BlockSize], plain[i:i+aes.BlockSize])
	}
	return out, nil
}

func eaRequest(kind, account string, cipher []byte) []byte {
	msg := make([]byte, 0, len(eaRequestPrefix)+len(kind)+len(account)+len(cipher)+5+len(eaZeroCode))
	msg = append(msg, eaRequestPrefix+kind+"|"...)
	msg = append(msg, account...)
	msg = append(msg, '|')
	msg = append(msg, cipher...)
	msg = append(msg, "|2|"...)
	msg = append(msg, eaZeroCode...)
	return msg
}

// 登录回执是 "2"/"3" 或负数错误码，以短暂静默判定一条文本回复结束。
func eaReadReply(conn net.Conn, deadline time.Time) (string, error) {
	buf := make([]byte, 0, 64)
	tmp := make([]byte, 64)
	for {
		limit := deadline
		if len(buf) > 0 {
			if idle := time.Now().Add(eaReplyIdleGrace); idle.Before(limit) {
				limit = idle
			}
		}
		if err := conn.SetReadDeadline(limit); err != nil {
			return "", err
		}
		n, err := conn.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if len(buf) > 64 {
				return "", ErrEAService
			}
			continue
		}
		if err != nil {
			if len(buf) > 0 {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					break
				}
				if errors.Is(err, io.EOF) {
					break
				}
			}
			return "", err
		}
	}
	if len(buf) == 0 {
		return "", ErrEAService
	}
	return strings.TrimSpace(string(buf)), nil
}

// FetchEADirectory 使用 263EA 客户端协议读取该账号可见的企业通讯录快照。
func FetchEADirectory(ctx context.Context, addr, account, password string) (Snapshot, error) {
	if !validEmail(account) || password == "" || len(password) > 128 {
		return Snapshot{}, ErrEAAccount
	}
	cipher, err := eaCipher(password)
	if err != nil {
		return Snapshot{}, err
	}
	conn, _, err := sysproxy.DialTCPContext(ctx, nil, addr)
	if err != nil {
		return Snapshot{}, ErrSource
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline := time.Now().Add(30 * time.Second)
	if due, ok := ctx.Deadline(); ok && due.Before(deadline) {
		deadline = due
	}
	if _, err = conn.Write(eaRequest("110101", account, cipher)); err != nil {
		return Snapshot{}, ErrSource
	}
	reply, err := eaReadReply(conn, deadline)
	if err != nil {
		return Snapshot{}, ErrSource
	}
	if reply != "2" {
		if strings.HasPrefix(reply, "-") {
			return Snapshot{}, eaError(reply)
		}
		return Snapshot{}, ErrEAService
	}
	if _, err = conn.Write(eaRequest("110103", account, cipher)); err != nil {
		return Snapshot{}, ErrSource
	}
	sizeReply, err := eaReadReply(conn, deadline)
	if err != nil {
		return Snapshot{}, ErrSource
	}
	size, err := strconv.Atoi(sizeReply)
	if err != nil || size <= 0 || size > MaxBytes {
		if strings.HasPrefix(sizeReply, "-") {
			return Snapshot{}, eaError(sizeReply)
		}
		return Snapshot{}, ErrEAService
	}
	if _, err = conn.Write(eaRequest("110102", account, cipher)); err != nil {
		return Snapshot{}, ErrSource
	}
	if err = conn.SetReadDeadline(deadline); err != nil {
		return Snapshot{}, ErrSource
	}
	header := make([]byte, 33)
	if _, err = io.ReadFull(conn, header); err != nil {
		return Snapshot{}, ErrSource
	}
	digest := header[:32]
	if header[32] != '|' {
		return Snapshot{}, ErrEAService
	}
	if _, err = hex.DecodeString(string(digest)); err != nil {
		return Snapshot{}, ErrEAService
	}
	payload := make([]byte, size)
	if _, err = io.ReadFull(conn, payload); err != nil {
		return Snapshot{}, ErrSource
	}
	return eaDecode(payload, string(digest))
}
