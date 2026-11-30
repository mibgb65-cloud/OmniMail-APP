package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/services"
)

func TestToastBurstAndClear(t *testing.T) {
	msgs := make(chan toastMessage, 16)
	send := func(_ context.Context, msg toastMessage) error {
		msgs <- msg
		return nil
	}
	q := newSystemToastQueue(120*time.Millisecond, send)
	defer q.Stop()

	tags := []string{"工作", "QQ 个人", "企业", "备用"}
	addTo := func(target *SystemToastQueue, i int, tagIdx int) {
		tag := ""
		accID := fmt.Sprintf("acc-%d", tagIdx)
		if tagIdx >= 0 && tagIdx < len(tags) {
			tag = tags[tagIdx]
		}
		target.EnqueueMail(services.NotifyMailEvent{
			ProfileID:  "profile-test",
			MailID:     fmt.Sprintf("mail-%d", i),
			AccountID:  accID,
			AccountTag: tag,
			Sender:     "测试者",
			Subject:    fmt.Sprintf("主题%d", i),
		})
	}
	add := func(i int, tagIdx int) { addTo(q, i, tagIdx) }
	expect := func(a, b string, mail, account int) {
		t.Helper()
		select {
		case got := <-msgs:
			if got.title != a || got.body != b {
				t.Fatalf("通知格式不符: got=%v want=[%q %q]", got, a, b)
			}
			want := events.OpenMailIntent{ProfileID: "profile-test", AccountID: fmt.Sprintf("acc-%d", account), MailID: fmt.Sprintf("mail-%d", mail)}
			if got.target != want {
				t.Fatalf("通知定位元数据不正确：%+v", got.target)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("发送超时")
		}
	}

	// 1. 单封有短签与无短签
	add(0, 0)
	expect("新邮件 · 测试者", "工作 · 主题0", 0, 0)
	add(1, -1)
	expect("新邮件 · 测试者", "主题1", 1, -1)

	// 2. 窗口内连续入队 15 封（含 4 个账户短签与重复 MailID），验证 >3 个邮箱短签折叠与去重
	for i := range 15 {
		add(i, i%4)
		add(i, i%4)
	}
	expect("收到 15 封新邮件", "工作、QQ 个人、企业 等 4 个邮箱 · 最新：测试者 - 主题14", 14, 2)

	// 3. 持续间隔到达不无限顺延窗口（防饥饿）：留足虚拟化时钟裕度并确定性校验 deadline 恒定
	qBurst := newSystemToastQueue(500*time.Millisecond, send)
	defer qBurst.Stop()
	addTo(qBurst, 100, 0)
	qBurst.mu.Lock()
	firstDeadline := qBurst.deadline
	qBurst.mu.Unlock()
	time.Sleep(25 * time.Millisecond)
	addTo(qBurst, 101, 1)
	qBurst.mu.Lock()
	secondDeadline := qBurst.deadline
	qBurst.mu.Unlock()
	if firstDeadline.IsZero() || !secondDeadline.Equal(firstDeadline) {
		t.Fatalf("后续邮件入队不应顺延聚合窗口: first=%v second=%v", firstDeadline, secondDeadline)
	}
	expect("收到 2 封新邮件", "工作、QQ 个人 · 最新：测试者 - 主题101", 101, 1)

	// 4. ClearPending 按单账户与全量精准清理
	add(200, 0)
	add(201, 1)
	q.ClearPending("acc-0")
	expect("新邮件 · 测试者", "QQ 个人 · 主题201", 201, 1)

	add(300, 0)
	q.ClearPending("")
	select {
	case got := <-msgs:
		t.Fatalf("已清空仍弹通知: %v", got)
	case <-time.After(200 * time.Millisecond):
	}
}
