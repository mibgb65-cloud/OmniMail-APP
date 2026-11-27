package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"omnimail/services"
)

func TestToastBurstAndClear(t *testing.T) {
	msgs := make(chan [2]string, 16)
	q := newSystemToastQueue(30*time.Millisecond, func(_ context.Context, a, b string) error {
		msgs <- [2]string{a, b}
		return nil
	})
	defer q.Stop()

	tags := []string{"工作", "QQ 个人", "企业", "备用"}
	add := func(i int, tagIdx int) {
		tag := ""
		accID := fmt.Sprintf("acc-%d", tagIdx)
		if tagIdx >= 0 && tagIdx < len(tags) {
			tag = tags[tagIdx]
		}
		q.EnqueueMail(services.NotifyMailEvent{
			MailID:     fmt.Sprintf("mail-%d", i),
			AccountID:  accID,
			AccountTag: tag,
			Sender:     "测试者",
			Subject:    fmt.Sprintf("主题%d", i),
		})
	}
	expect := func(a, b string) {
		t.Helper()
		select {
		case got := <-msgs:
			if got != [2]string{a, b} {
				t.Fatalf("通知格式不符: got=%v want=[%q %q]", got, a, b)
			}
		case <-time.After(time.Second):
			t.Fatal("发送超时")
		}
	}

	// 1. 单封有短签与无短签
	add(0, 0)
	expect("新邮件 · 测试者", "工作 · 主题0")
	add(1, -1)
	expect("新邮件 · 测试者", "主题1")

	// 2. 窗口内连续入队 15 封（含 4 个账户短签与重复 MailID），验证 >3 个邮箱短签折叠与去重
	for i := range 15 {
		add(i, i%4)
		add(i, i%4)
	}
	expect("收到 15 封新邮件", "工作、QQ 个人、企业 等 4 个邮箱 · 最新：测试者 - 主题14")

	// 3. 持续间隔到达不无限顺延窗口（防饥饿）
	start := time.Now()
	add(100, 0)
	time.Sleep(15 * time.Millisecond)
	add(101, 1)
	expect("收到 2 封新邮件", "工作、QQ 个人 · 最新：测试者 - 主题101")
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("聚合窗口被异常拉长: %v", elapsed)
	}

	// 4. ClearPending 按单账户与全量精准清理
	add(200, 0)
	add(201, 1)
	q.ClearPending("acc-0")
	expect("新邮件 · 测试者", "QQ 个人 · 主题201")

	add(300, 0)
	q.ClearPending("")
	select {
	case got := <-msgs:
		t.Fatalf("已清空仍弹通知: %v", got)
	case <-time.After(80 * time.Millisecond):
	}
}
