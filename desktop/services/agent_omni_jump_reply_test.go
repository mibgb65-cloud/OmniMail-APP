package services

import (
	"strings"
	"testing"
)

func jumpModelReply(t *testing.T, mode string, n int, input string) string {
	t.Helper()
	wrong := toolRequest{"ui_navigate", `{"route":"mail","searchQuery":"other"}`}
	switch n {
	case 1:
		return toolReply(toolRequest{"search_mailbox", `{"sender":"other","view":"subjects"}`})
	case 2:
		return textReply("查到 [S1]。")
	case 3:
		if !strings.Contains(input, "S1 → S1") {
			t.Error("新任务未自动承接上一轮编号")
		}
		return toolReply(toolRequest{"search_mailbox", `{"subject":"同主题","view":"subjects","order":"asc"}`})
	case 4:
		return textReply("1. [S2] 第一封\n2. [S3] 第二封")
	}
	if mode == "ambiguous" {
		switch n {
		case 5:
			if !strings.Contains(input, "S2 · mail id=one") || !strings.Contains(input, "S3 · mail id=two") || strings.Contains(input, "id=other") {
				t.Error("整组候选未自动带入")
			}
			return toolReply(toolRequest{"request_input", `{"question":"你指的是哪封邮件？"}`})
		case 6:
			if !strings.Contains(input, "S3 · mail id=two") || strings.Contains(input, "id=one") || strings.Contains(input, "id=other") {
				t.Error("澄清后未聚焦唯一目标")
			}
			return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S3"}`})
		default:
			return textReply("已打开。")
		}
	}
	if n == 5 {
		if strings.Contains(input, "id=other") || !strings.Contains(input, "S3 · mail id=two") || !strings.Contains(input, "优先核对的本次编号") {
			t.Error("点名资料时仍沿用了旧的目标或整组候选")
		}
		return toolReply(toolRequest{"get_message", `{"mailId":"S3"}`})
	}
	if n == 6 {
		if mode == "no-citation" {
			return textReply("已核对邮件。")
		}
		return textReply("已核对 S3：内容吻合。")
	}
	if mode == "new-topic" {
		return textReply("独立要求。")
	}
	switch mode {
	case "manual":
		if n == 7 {
			return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S3"}`})
		}
		return textReply("已打开。")
	case "override":
		if n == 7 {
			if !strings.Contains(input, "S2 · mail id=one") || strings.Contains(input, "id=two") || strings.Contains(input, "id=other") {
				t.Error("未聚焦点名的新目标")
			}
			return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S2"}`})
		}
		return textReply("已打开。")
	case "conflict", "legacy", "free":
		if n == 7 {
			if strings.Contains(input, "id=other") {
				t.Error("引入了其他话题")
			}
			return toolReply(wrong)
		}
		if n == 8 {
			if mode == "free" {
				if !strings.Contains(input, "改成另一封") || !strings.Contains(input, "S2 · mail id=one") || !strings.Contains(input, "S3 · mail id=two") {
					t.Error("遗漏用户更正")
				}
				return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S2"}`})
			}
			if !strings.Contains(input, "S3 · mail id=two") || strings.Contains(input, "id=one") {
				t.Error("澄清后未聚焦目标")
			}
			return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S3"}`})
		}
		return textReply("已打开。")
	case "revoked":
		if n == 7 {
			if strings.Contains(input, "id=two") || strings.Contains(input, "改到北京时间15:00") {
				t.Error("撤权后仍提供原信")
			}
			return textReply("目标邮件已不可用。")
		}
	case "remapped":
		if n == 7 {
			if !strings.Contains(input, "S3 → S2") || !strings.Contains(input, "S2 · mail id=two") || strings.Contains(input, "id=other") {
				t.Error("未沿用上文邮件目标")
			}
			return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S2"}`})
		}
		return textReply("已打开。")
	}
	if n == 7 {
		if !strings.Contains(input, "S3 · mail id=two") || strings.Contains(input, "id=other") {
			t.Error("未复用上文的定位结果或混入无关话题")
		}
		return toolReply(toolRequest{"ui_navigate", `{"route":"mail","mailId":"S3"}`})
	}
	return textReply("已打开。")
}
