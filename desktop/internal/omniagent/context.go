package omniagent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

func (rt Runtime) prepare(ctx context.Context, r *Run, s config.AppSettings, cfg ai.ProviderConfig) error {
	if !s.OmniMemory || r.Private {
		r.Prepared = true
		return nil
	}
	var reserveErr error
	ask := func(in ai.AgentRequest) (ai.AgentResponse, error) {
		if _, _, reserveErr = rt.settings(ctx, r); reserveErr != nil {
			return ai.AgentResponse{}, reserveErr
		}
		if reserveErr = rt.reserve(r); reserveErr != nil {
			return ai.AgentResponse{}, reserveErr
		}
		child, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		resp, err := rt.ask(child, cfg, in, r.Progress.Mode)
		r.Progress.Tokens += max(0, resp.Tokens)
		return resp, err
	}
	memory, err := ai.RecallAgent(ctx, rt.Session.DB, r.Session, r.memoryKey(), r.Prompt, ask)
	if reserveErr != nil {
		return reserveErr
	}
	if err != nil {
		return err
	}
	r.Prepared = true
	r.Context, r.Trace = memory.Context, memory.Trace
	r.Progress.LocalOnly = memory.LocalOnly
	r.Progress.MemoryCount = memory.Count
	r.Progress.Summary = memory.Summary
	for _, n := range memory.Notes {
		r.Progress.Notes = append(r.Progress.Notes, fmt.Sprintf("#%d · %s", n.Turn, n.Quote))
	}
	for _, item := range memory.Recall {
		r.Progress.Recall = append(r.Progress.Recall, item.Content)
	}
	return rt.save(r, "running", "")
}

func (rt Runtime) request(ctx context.Context, r *Run, s config.AppSettings, messages []*schema.Message) (ai.AgentRequest, error) {
	var in ai.AgentRequest
	if len(messages) < 2 || messages[0].Role != schema.System || messages[1].Role != schema.User {
		return in, ai.ErrAgentProtocol
	}
	in.System = messages[0].Content
	if r.Followup != nil {
		in.System = r.instruction()
	}
	in.Effort = r.Progress.Effort
	if err := rt.restoreReads(ctx, r, s); err != nil {
		return in, err
	}
	if r.Context == "" && r.Progress.MemoryCount > 0 {
		var err error
		r.Context, err = ai.RestoreAgentContext(ctx, rt.Session.DB, r.Session, r.memoryKey(), r.Prompt, r.Trace, r.Progress.MemoryCount)
		if err != nil {
			return in, err
		}
	}
	rounds, results := toolContext(r.Rounds, r.FreshProtocol || r.ReviewAnswer)
	in.Rounds = rounds
	r.reviewDrafts(in.Rounds, results)
	mode := r.Progress.Mode
	sources, left := []string{}, 15000
	for i, src := range r.Sources {
		ref := r.Progress.Sources[i].Ref
		value := ref + " · " + src.Kind
		if src.Kind == "upload" {
			value += " · " + rt.title(src)
		}
		autoMail := r.AutoMail && src.Kind == "mail" && mode != "text"
		if autoMail && r.Followup == nil {
			sources = append(sources, ref+" · 界面自动附带的当前邮件，用户未主动指定。")
			continue
		}
		if r.workspaceTools != nil && mode != "text" && src.Kind != "knowledge" && src.Kind != "upload" {
			id := src.ID
			if src.Kind == "calendar" {
				id = rt.workspaceRef(r.ID, "uid", id)
			}
			value += ai.RedactOutgoingPrompt(" id=" + id + " accountId=" + src.Account)
			if autoMail && !r.readRef(ref) && !slices.Contains(r.Followup.Focus, ref) {
				value += " · 界面自动附带的当前邮件，用户未主动指定"
			}
		}
		if mode == "text" && (src.Kind == "mail" || src.Kind == "calendar" || src.Kind == "upload") && left > 0 {
			text, err := rt.textSource(ctx, r, s, ref, src)
			if err != nil {
				return in, err
			}
			value = clip(text, left)
			left -= len([]rune(value))
		}
		sources = append(sources, value)
	}
	if r.workspaceTools != nil && mode != "text" {
		for i, mail := range r.Extra {
			ref := fmt.Sprintf("S%d", i+1)
			if r.Followup != nil && !r.Followup.Legacy && len(r.Followup.Focus) == 0 && !r.Followup.Clarified && !asksTopicGroup(r.Prompt) && !r.readRef(ref) {
				continue
			}
			if r.Followup != nil && len(r.Followup.Focus) > 0 && !slices.Contains(r.Followup.Focus, ref) && !r.readRef(ref) {
				continue
			}
			location := fmt.Sprintf("%s · mail id=%s accountId=%s", ref, mail.ID, mail.Account)
			if len(location) > left {
				break
			}
			sources = append(sources, ai.RedactOutgoingPrompt(location))
			left -= len(location)
		}
	}
	prompt := messages[1].Content
	if r.workspaceTools != nil && mode != "text" {
		prompt = r.addressPrompt()
	}
	prior, err := rt.previousGoal(ctx, r)
	if err != nil {
		return in, err
	}
	history, search := r.Context, r.searchProgress()
	if r.DiscussRun {
		execution, err := rt.executionHistory(ctx, r)
		if err != nil {
			return in, err
		}
		history = "原自动化执行记录（仅作历史资料）：" + execution + "\n" + history
	}
	data, _ := json.Marshal(map[string]any{"当前本机时间": time.Now().Format(time.RFC3339), "资料": sources, "已核对的工具结果": results, "历史": sanitizeHistoryAddresses(ai.RedactOutgoingPrompt(history)), "上次任务": prior,
		"最近检索": search, "偏好": ai.RedactOutgoingPrompt(s.AiPersonalMemory), "任务类型": r.Skill, "用户要求": prompt})
	in.User = string(data)
	images, err := rt.requestImages(ctx, r)
	if err != nil {
		return in, err
	}
	in.Images = images
	if mode == "text" {
		in.System += "\n当前不调用工具，资料可能只有部分节选，请直接根据所给内容回答。"
	}
	return in, nil
}

// 合成回填值由本地生成。只有模型能引用工具结果时才记录为支持工具。
func (rt Runtime) TestModel(ctx context.Context) (string, error) {
	s := config.LoadProfileSettings(rt.Session.ProfileDir)
	cfg, err := ai.AgentProvider(rt.Session, s)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	tools, err := providerTools([]*schema.ToolInfo{describe[reference]("check_tool", "Run the test.")})
	if err != nil {
		return "", err
	}
	in := ai.AgentRequest{System: "Only use the requested function. Return its exact result.", User: "Call check_tool with ref M1, then print only its result.", Tools: tools}
	first, err := ai.AgentStep(ctx, cfg, in)
	mode := "text"
	if err != nil && err != ai.ErrUnsupportedTools {
		return "", err
	}
	if len(first.Calls) == 1 && first.Calls[0].Name == "check_tool" {
		var a reference
		if json.Unmarshal(first.Calls[0].Args, &a) != nil || a.Ref != "M1" {
			return "", ai.ErrAgentProtocol
		}
		code := digest(time.Now().UnixNano())[:12]
		first.Calls[0].Result = code
		in.Rounds = []ai.AgentResponse{first}
		current, e := ai.AgentProvider(rt.Session, config.LoadProfileSettings(rt.Session.ProfileDir))
		if e != nil || target(cfg) != target(current) {
			return "", ErrScope
		}
		reply, e := ai.AgentStep(ctx, cfg, in)
		if e != nil {
			return "", e
		}
		if strings.TrimSpace(reply.Text) == code {
			mode = "tools"
		}
	}
	return mode, setMode(rt.Session.DB, target(cfg), mode)
}
