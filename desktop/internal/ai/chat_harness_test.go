package ai

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"omnimail/internal/events"
	"omnimail/internal/storage"
)

func TestChatHarnessTraceAndCorrections(t *testing.T) {
	sess, s := setupMailActions(t)
	const question = "When is the review and how do we enter the building?"
	const detail = "取访客证需在南门登记"
	const original = "决定周五评审"
	const correction = "更正，评审改到周一"
	scope := sharingScope(s)
	for i := 1; i <= 30; i++ {
		q, a := fmt.Sprintf("普通问题%d", i), "记录已更新"
		switch i {
		case 1:
			q = original
		case 2:
			q = "必须提前预约"
		case 3:
			a = strings.Repeat("甲", 1800) + detail + " demo@example.test" + strings.Repeat("乙", 1800)
		case 4:
			a = "助手建议线上评审"
		case 19:
			q = correction
		}
		if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "model", fmt.Sprint(i), q, a, scope); err != nil {
			t.Fatal(err)
		}
	}
	var plans, answers atomic.Int32
	s.AiBaseURL = memoryServer(t, func(messages []ChatMessage) string {
		body := messages[len(messages)-1].Content
		if strings.Contains(body, "demo@example.test") {
			t.Error("原文未脱敏")
		}
		if strings.Contains(messages[0].Content, "previousSummary") {
			var data plannerInput
			if err := json.Unmarshal([]byte(body), &data); err != nil {
				t.Error(err)
			}
			switch plans.Add(1) {
			case 1:
				if len(data.Update) != 18 || strings.Contains(body, detail) {
					t.Error("应只提供压缩后的候选，原文中段需按语义从本机找回")
				}
				return `{"summary":"周五评审，需预约。","phrases":["访客证"],"notes":[{"turn":1,"kind":"decision","quote":"决定周五评审"},{"turn":2,"kind":"constraint","quote":"必须提前预约"},{"turn":4,"kind":"decision","quote":"助手建议线上评审"},{"turn":42,"kind":"decision","quote":"伪造"}]}`
			case 2:
				if len(data.Notes) != 2 || len(data.Update) != 1 || !strings.Contains(data.Update[0], correction) {
					t.Error("更正轮次应及时更新旧记录")
				}
				return `{"summary":"周一评审，需预约。","matches":[3],"phrases":["访客证"],"notes":[{"turn":19,"kind":"decision","quote":"更正，评审改到周一","replaces":1}]}`
			default:
				return "invalid"
			}
		}
		n := answers.Add(1)
		if n <= 2 && !strings.Contains(body, detail) {
			t.Error("换一种语言追问，缺少长文中段原文")
		}
		if n >= 2 && (!strings.Contains(body, correction) || !strings.Contains(body, "必须提前预约")) {
			t.Error("跨批次更新丢失约束或更正")
		}
		return "已核对"
	})
	saveActionSettings(t, sess, s)
	bus := events.NewBus()
	gw := NewGateway(bus)
	done := make(chan bool, 1)
	bus.Subscribe(func(name string, _ any) {
		if name == events.AiDone || name == events.AiError {
			done <- name == events.AiDone
		}
	})
	ask := func() ChatMemory {
		t.Helper()
		if _, err := gw.AskMailStream(sess, AskMailRequest{MailID: "mail-a", Question: question, ConsentConfirmed: true}); err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-done:
			if !ok {
				t.Fatal("问答失败")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("问答超时")
		}
		m, err := PreviewChatMemory(t.Context(), sess, "mail-a", "", false)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	m := ask()
	if len(m.Notes) != 2 || len(m.LastRecall) != 2 || !strings.Contains(m.LastRecall[1].Content, detail) {
		t.Fatal("未正确核对用户原话与语义检索的原文")
	}
	m = ask()
	if len(m.Notes) != 2 || m.Notes[1].Replaces != 1 || m.Notes[1].Quote != correction || m.Through != 19 {
		t.Fatal("更新未替代旧决定")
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
	replay, err := PreviewChatMemory(t.Context(), sess, "mail-a", "无关问题", false)
	if err != nil || len(replay.LastRecall) != 2 || replay.LastRecall[1].Content != m.LastRecall[1].Content || !strings.Contains(replay.LastRecall[1].Content, detail) {
		t.Fatal("重启后无法复现上次引用的原文")
	}
	if m = ask(); !m.LocalOnly || len(m.Notes) != 2 || m.Through != 19 || len(m.LastRecall) != 0 || plans.Load() != 3 || answers.Load() != 3 {
		t.Fatal("整理异常时应恢复已知状态并使用本机检索")
	}
	if err := gw.ClearMailChat(t.Context(), sess, "mail-a"); err != nil {
		t.Fatal(err)
	}
	if m, err := PreviewChatMemory(t.Context(), sess, "mail-a", "", false); err != nil || len(m.Notes) > 0 || m.LocalOnly || m.Total != 0 {
		t.Fatal("清空后遗留记忆")
	}
}

func TestChatPlannerEscapedInputBudget(t *testing.T) {
	m := ChatMemory{Total: 1012, Summary: strings.Repeat("&", 900)}
	for range 1000 {
		m.catalog = append(m.catalog, strings.Repeat("<>&", 90))
	}
	input, allowed, through := m.semanticInput(strings.Repeat("<", 8000))
	var parsed plannerInput
	if utf8.RuneCountInString(input) > plannerChars || json.Unmarshal([]byte(input), &parsed) != nil || through < 1 || !parsed.Partial || len(allowed) == 0 || len(parsed.Update) != through {
		t.Fatal("转义后超过预算或中断了连续的增量总结")
	}
}

func TestChatClippedRecentRecall(t *testing.T) {
	sess, s := setupMailActions(t)
	scope := sharingScope(s)
	const detail = "从西门取车"
	long := strings.Repeat("甲", 3650) + detail + strings.Repeat("乙", 3650)
	if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "model", "one", "安排", long, scope); err != nil {
		t.Fatal(err)
	}
	req := AskMailRequest{MailID: "mail-a", Question: "Where do I collect the vehicle?"}
	m, err := buildChatMemory(t.Context(), sess.DB, req.MailID, scope, req.Question, true)
	if err != nil || !m.needsRecall() || len(m.Recent) != 2 || strings.Contains(m.Recent[1].Content, detail) {
		t.Fatal("没有标出超出近期窗口的长文")
	}
	s.AiBaseURL = memoryServer(t, func(msgs []ChatMessage) string { return `{"phrases":["取车"]}` })
	cfg := resolveProviderConfig(sess, s)
	trace := m.refine(t.Context(), sess.DB, cfg, scope, req, "zh-CN", true)
	if trace == nil || len(trace.Sources) != 1 || !strings.Contains(m.Recent[1].Content, detail) || len(m.Related) > 0 || utf8.RuneCountInString(m.Recent[1].Content) > 2200 {
		t.Fatal("近期长回答的中段未恢复或重复注入")
	}
}

func TestChatRedactionDoesNotTriggerPlanner(t *testing.T) {
	sess, s := setupMailActions(t)
	scope := sharingScope(s)
	if err := appendChatTurnsToDB(t.Context(), sess.DB, "mail-a", "model", "one", "抄送谁？", "示例 user-for-testing@example.test", scope); err != nil {
		t.Fatal(err)
	}
	m, err := buildChatMemory(t.Context(), sess.DB, "mail-a", scope, "还有吗", true)
	if err != nil || m.needsRecall() || len(m.Recent) != 2 || strings.Contains(m.Recent[1].Content, "@") {
		t.Fatal("短对话脱敏后不应再请求模型整理")
	}
}

func TestChatNoteKeepsNegation(t *testing.T) {
	m := ChatMemory{userExcerpts: []string{"进度已更新。请不要周五发送，等确认时间后再发。", "Do not share until I confirm."}}
	notes := m.mergeNotes([]ChatMemoryNote{{Turn: 1, Kind: "constraint", Quote: "周五发送"}, {Turn: 2, Kind: "constraint", Quote: "share"}}, 2)
	if len(notes) != 2 || notes[0].Quote != "请不要周五发送，等确认时间后再发" || notes[1].Quote != "Do not share until I confirm." {
		t.Fatal("漏掉用户原话的否定或前置条件")
	}
}
