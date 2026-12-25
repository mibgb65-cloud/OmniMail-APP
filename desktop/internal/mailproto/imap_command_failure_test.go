package mailproto

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

func TestIMAPProbeDistinguishesGreetingAndAuthenticateRejection(t *testing.T) {
	for _, command := range []string{"GREETING", "AUTHENTICATE XOAUTH2"} {
		t.Run(command, func(t *testing.T) {
			ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			_ = ln.SetDeadline(time.Now().Add(3 * time.Second))
			serverResult := make(chan error, 1)
			go func() { serverResult <- rejectIMAPCommand(ln, command) }()

			cfg := EndpointConfig{
				ImapHost: "127.0.0.1", ImapPort: ln.Addr().(*net.TCPAddr).Port,
				ImapSecurity: "NONE", Provider: "outlook", AuthMode: "oauth",
				Email: "test@example.invalid", Secret: "fake-access",
			}
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, err = ConnectIMAP(ctx, cfg, nil)
			_ = ln.Close()
			if serverErr := <-serverResult; serverErr != nil {
				t.Fatalf("模拟服务端：%v；客户端：%v", serverErr, err)
			}
			var status *imap.Error
			if !errors.As(err, &status) || status.Type != imap.StatusResponseTypeNo {
				t.Fatalf("必须保留底层 IMAP NO 状态，实际：%v", err)
			}
			stage := "登录验证"
			if command == "GREETING" {
				stage = "建立连接"
			}
			want := stage + " · 直连 · 身份已验证，但暂时无法连接邮箱"
			if detail := imapProbeErrorDetail(err, cfg); detail != want {
				t.Fatalf("诊断应区分失败阶段：%q", detail)
			}
		})
	}
}

func rejectIMAPCommand(ln *net.TCPListener, command string) error {
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	const response = " NO User is authenticated but not connected.\r\n"
	if command == "GREETING" {
		return writeIMAPRejection(conn, "*"+response)
	}
	if _, err = io.WriteString(conn, "* OK [CAPABILITY IMAP4rev1 AUTH=XOAUTH2 SASL-IR] ready\r\n"); err != nil {
		return err
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return err
	}
	tag, args, ok := strings.Cut(line, " ")
	if !ok || !strings.HasPrefix(args, command+" ") {
		return fmt.Errorf("未收到预期 IMAP 命令 %s", command)
	}
	return writeIMAPRejection(conn, tag+response)
}

func writeIMAPRejection(conn net.Conn, response string) error {
	if _, err := io.WriteString(conn, response); err != nil {
		return err
	}
	// 等待客户端关闭，避免服务端抢先断开掩盖已发送的失败响应。
	_, err := io.Copy(io.Discard, conn)
	return err
}
