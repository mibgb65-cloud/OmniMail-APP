package outbox

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-smtp"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

func TestSendNowOwnsUndoWindow(t *testing.T) {
	sess := openTestOutboxSession(t)
	bus := events.NewBus()
	scheduler := NewScheduler(nil, bus)
	var calls atomic.Int32
	scheduler.SetTransportOverride(func(context.Context, mailproto.EndpointConfig, string, []string, []byte) error {
		calls.Add(1)
		return nil
	})
	stages := make(chan string, 8)
	bus.Subscribe(func(name string, payload any) {
		if name == events.SendProgress {
			stages <- payload.(events.SendProgressPayload).Stage
		}
	})
	scheduler.OnSessionOpened(sess)
	t.Cleanup(func() { scheduler.OnSessionClosing(sess) })
	enqueue := func() OutboxJobDTO {
		draft, err := CreateDraft(sess.DB, config.LoadProfileSettings(sess.ProfileDir), CreateDraftRequest{Mode: "new", PrefillTo: []string{"test@example.test"}, Subject: "fixture", Body: "hello"})
		if err != nil {
			t.Fatal(err)
		}
		job, err := scheduler.SendDraft(sess, SendDraftRequest{DraftID: draft.ID})
		if err != nil || job.NotBeforeAt <= time.Now().UnixMilli() {
			t.Fatal("未进入撤销窗口", err)
		}
		return job
	}
	canceled := enqueue()
	if _, err := scheduler.UndoSend(sess, canceled.ID); err != nil {
		t.Fatal(err)
	}
	if scheduler.SendNow(sess, canceled.ID) == nil {
		t.Fatal("撤销后不应发送")
	}
	job := enqueue()
	if len(stages) != 0 {
		t.Fatal("尚未投递就开始展示上传进度")
	}
	if err := scheduler.SendNow(sess, job.ID); err != nil {
		t.Fatal(err)
	}
	if scheduler.SendNow(sess, job.ID) == nil {
		t.Fatal("重复点击不应再次投递")
	}
	if _, err := scheduler.UndoSend(sess, job.ID); err == nil {
		t.Fatal("立即发送后窗口应已关闭")
	}
	for _, want := range []string{"sending", "sent"} {
		select {
		case got := <-stages:
			if got != want {
				t.Fatalf("发件进度 %s，期望 %s", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("立即发送未唤醒队列，等待状态 %s", want)
		}
	}
	if calls.Load() != 1 || time.Now().UnixMilli() >= job.NotBeforeAt {
		t.Fatalf("未在撤销窗口内完成唯一一次投递，投递次数 %d", calls.Load())
	}
}

func TestSMTPTransferWaitsForFinalReply(t *testing.T) {
	for _, reply := range []string{"250 accepted\r\n", "550 rejected\r\n", ""} {
		clientConn, server := net.Pipe()
		client := smtp.NewClient(clientConn)
		client.CommandTimeout, client.SubmissionTimeout = 3*time.Second, 3*time.Second
		bus := events.NewBus()
		updates := make(chan events.SendProgressPayload, 100)
		bus.Subscribe(func(name string, payload any) {
			if name == events.SendProgress {
				updates <- payload.(events.SendProgressPayload)
			}
		})
		raw := bytes.Repeat([]byte("line of data\r\n"), 10000)
		result := make(chan error, 1)
		go func() {
			defer client.Close()
			progress := NewScheduler(nil, bus).startSending("fixture")
			payload := mimePayload{reader: bytes.NewReader(raw), size: int64(len(raw))}
			err := submitSMTPMessage(client, "sender@example.test", []string{"receiver@example.test"}, payload, progress, gmailDeliveryUnconfirmed())
			if err == nil {
				progress.emit("sent")
			}
			progress.finish()
			result <- err
		}()
		_ = server.SetDeadline(time.Now().Add(4 * time.Second))
		reader := bufio.NewReader(server)
		for _, line := range []string{"220 fixture ESMTP\r\n", "250 fixture\r\n", "250 sender ok\r\n", "250 recipient ok\r\n"} {
			if _, err := io.WriteString(server, line); err != nil {
				t.Fatal(err)
			}
			if _, err := reader.ReadString('\n'); err != nil {
				t.Fatal(err)
			}
		}
		_, _ = io.WriteString(server, "354 send data\r\n")
		received := 0
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if line == ".\r\n" {
				break
			}
			received += len(line)
		}
		var last events.SendProgressPayload
		partial := false
		for len(updates) > 0 {
			p := <-updates
			if p.Stage == "sent" || p.WrittenBytes < last.WrittenBytes || p.WrittenBytes > p.TotalBytes {
				t.Fatal("确认前进度错误", p)
			}
			if p.Stage == "uploading" && p.WrittenBytes > 0 && p.WrittenBytes < p.TotalBytes {
				partial = true
			}
			last = p
		}
		if !partial || received != len(raw) || last.Stage != "confirming" || last.WrittenBytes != int64(received) || last.TotalBytes != last.WrittenBytes {
			t.Fatal("写入量与服务器收到的内容不符", received, last)
		}
		if reply != "" {
			_, _ = io.WriteString(server, reply)
		}
		server.Close()
		err := <-result
		if len(updates) != 1 {
			t.Fatal("未正确结束进度")
		}
		final := <-updates
		if reply == "" && apperr.CodeOf(err) != apperr.CodeDeliveryUnconfirmed {
			t.Fatal("响应丢失不能假定投递成功", err)
		}
		accepted := reply == "250 accepted\r\n"
		if accepted != (err == nil) || accepted != (final.Stage == "sent") {
			t.Fatal("服务器响应与状态不符", err, final)
		}
	}
}
