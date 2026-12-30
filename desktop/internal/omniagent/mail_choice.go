package omniagent

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"

	"omnimail/internal/ai"
)

// 模型判断这次是否在谈某一封原信。应用仅核对候选、操作参数和用户的补充，避免依赖特定说法。
func (r *Run) needsMailChoice() bool {
	if f := r.Followup; f != nil {
		return f.aboutOne() && len(f.Focus) != 1 && !f.Clarified
	}
	return false
}

func (r *Run) pendingMailChoice(question string) bool {
	f := r.Followup
	if f == nil || f.Clarified || len(f.Focus) == 1 {
		return false
	}
	q := strings.ToLower(question)
	return strings.Contains(q, "哪封") || strings.Contains(q, "哪一封") || strings.Contains(q, "which email") || strings.Contains(q, "which mail") || strings.Contains(q, "which message")
}

func (e *execution) askMailChoice() (*schema.Message, error) {
	r := e.run
	f := r.Followup
	if f != nil && f.Clarified {
		return schema.AssistantMessage("操作目标仍与您确认的邮件不一致，已停止这次操作。", nil), nil
	}
	args, err := json.Marshal(promptInput{Question: "你指的是哪封邮件？"})
	if err != nil {
		return nil, err
	}
	call := ai.AgentCall{ID: fmt.Sprintf("mail-choice-%d", r.Seq), Name: "request_input", Args: args}
	if err = r.validateCall(&call); err != nil {
		return nil, err
	}
	// 原模型批次已被澄清问题替换，后续从已核对的工具结果重建对话。
	r.AskingMail, r.FreshProtocol = true, true
	return e.queueTools(ai.AgentResponse{Calls: []ai.AgentCall{call}})
}

// 候选主题和收信时间只在本地确认卡展示，不放进模型的工具参数或用户回答。
func (r *Run) mailChoiceQuestion() string {
	var items []string
	for _, src := range r.Progress.Sources {
		if r.Followup == nil || !slices.Contains(r.Followup.Focus, src.Ref) {
			continue
		}
		mail, ok := r.mailByRef(src.Ref)
		if !ok {
			continue
		}
		r.applyMatch(&mail, src.Ref)
		line := src.Ref + " " + clip(strings.Join(strings.Fields(src.Label), " "), 35)
		if mail.MatchTime > 0 {
			line += " · " + time.UnixMilli(mail.MatchTime).Format("2006-01-02 15:04")
		}
		items = append(items, line)
		if len(items) == 8 {
			break
		}
	}
	switch len(items) {
	case 0:
		return "我没能核对到上文的邮件。请告诉我主题、发件人或其他线索。"
	case 1:
		return "最近讨论的是 " + items[0] + "。这次要处理这封吗？可以回复编号或说明新的目标。"
	}
	header := "你指的是哪封邮件？可以回复本次编号，或补充其他线索。"
	if len(items) < len(r.Followup.Focus) {
		header += fmt.Sprintf("共 %d 封，先列出 %d 封。", len(r.Followup.Focus), len(items))
	}
	return header + "\n" + strings.Join(items, "\n")
}

func choiceRef(answer string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(answer), "[]【】 "))
}

func (r *Run) unknownMailChoice(answer string) bool {
	ref := choiceRef(answer)
	_, found := r.mailByRef(ref)
	return !found && mailMentions(ref)[ref]
}

func (r *Run) applyMailChoice(answer string) {
	if !r.AskingMail {
		return
	}
	r.AskingMail = false
	f := r.Followup
	if f == nil {
		return
	}
	f.Clarified = true
	ref := choiceRef(answer)
	if _, ok := r.mailByRef(ref); ok {
		f.Single, f.Focus = new(true), []string{ref}
		return
	}
	// 自由补充可能改变目标，交回模型结合最新用户回答理解。
	f.Single, f.Focus = nil, nil
}
