package mailproto

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestConnectIMAPCancelDuringGreeting(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		cli, err := ConnectIMAP(ctx, EndpointConfig{ImapHost: "127.0.0.1", ImapPort: ln.Addr().(*net.TCPAddr).Port, ImapSecurity: "NONE"}, nil)
		if cli != nil {
			_ = cli.Close()
		}
		done <- err
	}()
	if err := ln.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	conn, err := ln.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("已取消的连接仍然成功")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("取消后仍在等待服务器问候")
	}
}
