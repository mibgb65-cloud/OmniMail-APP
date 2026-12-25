package ai

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/storage"
)

func TestLongConversationRecallAndClear(t *testing.T) {
	sess, settings := setupMailActions(t)
	settings.AiPersonalMemory = "先说明最新进度"
	saveActionSettings(t, sess, settings)
	scope := sharingScope(settings)
	gw := NewGateway(nil)
	ctx := t.Context()
	if _, err := saveMailInsight(ctx, sess.DB, "mail-a", "test", "", map[string]any{"summary": "摘要", "draftReply": "草稿"}, true); err != nil {
		t.Fatal(err)
	}
	for i := range 36 {
		q, a := fmt.Sprintf("问题 %d", i), fmt.Sprintf("答复 %d", i)
		switch i {
		case 0:
			q, a = "订单 BK724 什么时候交货？", "周五发货，通知 test@example.org"
		case 1:
			q, a = "更正 BK724 交期，改为下周一", "收到，以新交期为准。"
		case 2:
			q, a = "请记住，必须先核对样品", "已确认。"
		}
		if err := appendChatTurnsToDB(ctx, sess.DB, "mail-a", "model", fmt.Sprint(i), q, a, scope); err != nil {
			t.Fatal(err)
		}
	}
	if err := appendChatTurnsToDB(ctx, sess.DB, "mail-b", "model", "other", "BK724", "另一封", scope); err != nil {
		t.Fatal(err)
	}
	if err := storage.CheckpointAndClose(sess.DB); err != nil {
		t.Fatal(err)
	}
	db, err := storage.OpenProfileDB(sess.ProfileDir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	sess.DB = db
	const question = "之前的 bk724 交期是什么时候？"
	memory, err := PreviewChatMemory(ctx, sess, "mail-a", question, false)
	if err != nil || memory.Total != 36 || len(memory.Recent) <= 6 || len(memory.Related) < 4 ||
		memory.Related[0].ID != "0-user" || memory.Related[2].ID != "1-user" {
		t.Fatalf("重启后缺少最早的订单或更正，近期 %d，相关 %d，错误 %v", len(memory.Recent), len(memory.Related), err)
	}
	if !strings.Contains(strings.Join(memory.Highlights, ""), "核对样品") {
		t.Fatal("早期约束未被保留")
	}
	encoded, _ := json.Marshal(buildAskMessages("正文", memory, question, true, "zh-CN", settings.AiPersonalMemory))
	if strings.Contains(string(encoded), "另一封") || strings.Contains(string(encoded), "@") || !strings.Contains(string(encoded), "下周一") {
		t.Fatal("混入其他邮件、缺少脱敏或遗漏更正")
	}
	_, turns, err := gw.GetCachedInsight(ctx, db, "mail-a")
	if err != nil {
		t.Fatal(err)
	}
	var before int64
	for {
		page, err := ReadChatArchive(ctx, sess, "mail-a", before, false)
		if err != nil || len(page.Turns) > 20 {
			t.Fatalf("归档分页错误 %v", err)
		}
		turns = append(page.Turns, turns...)
		if page.Before == 0 {
			break
		}
		if before != 0 && page.Before >= before {
			t.Fatal("游标未推进")
		}
		before = page.Before
	}
	if len(turns) != 72 {
		t.Fatalf("历史不完整，共 %d 条", len(turns))
	}
	for i, turn := range turns {
		if turn.ID != fmt.Sprintf("%d-%s", i/2, []string{"user", "assistant"}[i%2]) {
			t.Fatal("跨页乱序或重复")
		}
	}
	for _, changed := range []string{"", "已改用精简风格"} {
		settings.AiPersonalMemory = changed
		saveActionSettings(t, sess, settings)
		if m, err := PreviewChatMemory(ctx, sess, "mail-a", question, false); err != nil || m.Total != 0 {
			t.Fatal("旧偏好问答越界")
		}
	}
	release, err := gw.beginChatOperation(ctx, sess, "mail-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := gw.ClearMailChat(ctx, sess, "mail-a"); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("问答进行中应阻止清空")
	}
	release()
	if err := gw.ClearMailChat(ctx, sess, "mail-a"); err != nil {
		t.Fatal(err)
	}
	ins, turns, err := gw.GetCachedInsight(ctx, db, "mail-a")
	if err != nil || len(turns) > 0 || ins == nil || ins.Summary != "摘要" || ins.DraftReply != "草稿" {
		t.Fatal("清空影响了摘要或草稿")
	}
	if m, err := buildChatMemory(ctx, db, "mail-a", scope, question, true); err != nil || m.Total != 0 {
		t.Fatal("清空后仍有归档问答")
	}
	if _, other, err := gw.GetCachedInsight(ctx, db, "mail-b"); err != nil || len(other) != 2 {
		t.Fatal("清空波及其他邮件")
	}
}

func TestChatMemoryBudgetAndScope(t *testing.T) {
	sess, s := setupMailActions(t)
	for i := range 25 {
		s.AiIncludeSenderName = i == 0
		a := strings.Repeat("字", 4800) + "装运港为上海"
		if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "test", fmt.Sprint(i), "确认交期", a, sharingScope(s)); err != nil {
			t.Fatal(err)
		}
	}
	for _, history := range []bool{false, true} {
		s.AiIncludeChatHistory = history
		m, err := buildChatMemory(t.Context(), sess.DB, "mail-a", sharingScope(s), "装运港", true)
		if err != nil {
			t.Fatal(err)
		}
		if !history && m.Total != 0 {
			t.Fatal("已关闭历史时附带了对话")
		}
		if history && (m.Total != 24 || len(m.Related) == 0 || !strings.Contains(m.Related[1].Content, "上海")) {
			t.Fatal("未按范围筛选或长回答末尾命中丢失")
		}
		var size int
		for _, msg := range buildAskMessages("正文", m, "装运港", true, "zh-CN", "") {
			size += utf8.RuneCountInString(msg.Content)
		}
		if size > 13500 {
			t.Fatalf("上下文超出预算 %d", size)
		}
	}
}

func TestMailChatGuardAcrossPagesAndPreview(t *testing.T) {
	sess, s := setupMailActions(t)
	s.AiProvider, s.AiBaseURL = "ollama", "http://localhost:11434"
	saveActionSettings(t, sess, s)
	ctx := t.Context()
	gw := NewGateway(nil)
	for i := range 13 {
		if err := appendChatTurnsToDB(ctx, sess.DB, "mail-a", "test", fmt.Sprint(i), "验证码 482910 有效吗？", "已过期", sharingScope(s)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sess.DB.Exec(`UPDATE messages SET subject='登录验证码' WHERE id='mail-a'`); err != nil {
		t.Fatal(err)
	}
	for _, override := range []bool{false, true, false} {
		_, turns, recentErr := gw.ReadMailInsight(ctx, sess, "mail-a", override)
		page, pageErr := ReadChatArchive(ctx, sess, "mail-a", 0, override)
		preview, previewErr := PreviewChatMemory(ctx, sess, "mail-a", "验证码", override)
		if override {
			raw, _ := json.Marshal(preview)
			if len(turns) != 20 || len(page.Turns) != 6 || preview.Total != 13 || strings.Contains(string(raw), "482910") {
				t.Fatal("放行后未正确显示完整记录或预览未强制脱敏")
			}
		} else {
			for _, err := range []error{recentErr, pageErr, previewErr} {
				if apperr.CodeOf(err) != apperr.CodeAiSensitiveSoftBlocked {
					t.Fatal("未授权时应拦截所有问答数据读取")
				}
			}
		}
	}
	if _, err := sess.DB.Exec(`UPDATE messages SET ai_blocked=1 WHERE id='mail-a'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := gw.ReadMailInsight(ctx, sess, "mail-a", true); apperr.CodeOf(err) != apperr.CodeAiSensitiveBlocked {
		t.Fatal("禁止读取的邮件不可放行")
	}
}
