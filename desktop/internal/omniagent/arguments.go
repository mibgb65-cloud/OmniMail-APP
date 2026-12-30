package omniagent

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"strings"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

type arguments struct {
	Section        string          `json:"section"`
	TaskID         string          `json:"taskId"`
	Revision       int             `json:"revision"`
	Changes        string          `json:"changes"`
	Title          string          `json:"title"`
	Ref            string          `json:"ref"`
	Query          string          `json:"query"`
	Cursor         string          `json:"cursor"`
	Alternatives   []termExpansion `json:"alternatives"`
	History        bool            `json:"history"`
	Days           *int            `json:"days,omitempty"`
	Start          string          `json:"start"`
	End            string          `json:"end"`
	Requested      string          `json:"requested"`
	Minutes        int             `json:"minutes"`
	Offset         int             `json:"offset"`
	Body           string          `json:"body"`
	Question       string          `json:"question"`
	Command        string          `json:"command"`
	Cwd            string          `json:"cwd"`
	TimeoutSeconds int             `json:"timeoutSeconds"`
}

var (
	errArguments     = errors.New("请按工具声明提供必填参数，移除多余、重复或空值字段。")
	errReference     = errors.New("请使用本次已选资料的编号，例如 M1。")
	errSearchQuery   = errors.New("请提供 1 至 100 字的检索关键词 query，多个关键词用空格分隔。")
	errSearchRange   = errors.New("请用 days 指定最近 1 至 31 天，或同时提供带时区的 RFC3339 时间 start 和 end。起止时间须递增且最多跨 31 天。")
	errSearchAccount = errors.New("请用 ref 指定目标邮箱对应的已选资料编号，例如 M1。邮箱不明确时先向用户确认。")
)

func (r *Run) parse(c ai.AgentCall) (arguments, Source, error) {
	var a arguments
	var src Source
	if !r.available(c.Name) {
		return a, src, ErrScope
	}
	values, err := declaredFields(c)
	if err != nil {
		return a, src, err
	}
	if json.Unmarshal(c.Args, &a, json.RejectUnknownMembers(true)) != nil {
		return a, src, errArguments
	}
	if !config.ValidAiText(a.Body, 8000) || !config.ValidAiText(a.Question, 500) || !config.ValidAiText(a.Command, 4000) || !config.ValidAiText(a.Cwd, 1024) || a.TimeoutSeconds < 0 || a.TimeoutSeconds > 120 || a.Offset < 0 || a.Offset > 64000 && c.Name != "read_automations" {
		return a, src, errArguments
	}
	switch c.Name {
	case "run_command":
		if strings.TrimSpace(a.Command) == "" {
			return a, src, errArguments
		}
		if a.TimeoutSeconds == 0 {
			a.TimeoutSeconds = 30
		}
		return a, src, nil
	case "read_automations":
		return a, src, a.inquiry().Validate()
	case "configure_automation":
		return a, src, a.change().Validate()
	case "automation_preview":
		return a, src, nil
	case "request_input":
		if strings.TrimSpace(a.Question) == "" {
			return a, src, errArguments
		}
		return a, src, nil
	case "reply_preview":
		if r.workspaceTools != nil && strings.HasPrefix(a.Ref, "S") {
			mail, ok := r.mailByRef(a.Ref)
			if !ok || !r.readRef(a.Ref) {
				return a, src, errors.New("请指定本次已核对的检索结果编号，例如 S1。")
			}
			return a, mail, nil
		}
	case "search_messages":
		if values["cursor"] != nil {
			return r.pageArguments(a, values)
		}
		if err := r.searchDefaults(&a, values); err != nil || a.Ref == "" {
			if err == nil && r.Followup != nil {
				src.Account = r.Followup.Account
			}
			return a, src, err
		}
	}
	if c.Name == "read_selected_mail" && r.workspaceTools != nil {
		a.Ref = strings.ToUpper(strings.TrimSpace(a.Ref))
	}
	for i, s := range r.Sources {
		if i < len(r.Progress.Sources) && r.Progress.Sources[i].Ref == a.Ref {
			if c.Name == "search_messages" && s.Account == "" {
				return a, src, errSearchAccount
			}
			return a, s, nil
		}
	}
	if c.Name == "read_selected_mail" && r.workspaceTools != nil {
		if exactMailRef.MatchString(a.Ref) && strings.HasPrefix(a.Ref, "M") {
			return a, src, errReference
		}
		return a, src, errors.New("read_selected_mail 只能读取本次所选资料的 M 编号；检索结果 S 编号或真实邮件 ID 请改用 get_message。")
	}
	return a, src, errReference
}

func (r *Run) searchDefaults(a *arguments, fields map[string]jsontext.Value) error {
	a.Query = searchKeywords(a.Query)
	if a.Query == "" || !config.ValidAiText(a.Query, 100) {
		return errSearchQuery
	}
	if err := a.validateExpansions(); err != nil {
		return err
	}
	if fields["ref"] == nil && !(r.AutoMail && r.Followup != nil) {
		var account string
		for i, src := range r.Sources {
			if src.Account == "" {
				continue
			}
			if account != "" && account != src.Account || i >= len(r.Progress.Sources) {
				return errSearchAccount
			}
			if account == "" {
				account, a.Ref = src.Account, r.Progress.Sources[i].Ref
			}
		}
	}
	if a.Ref == "" && (fields["ref"] != nil || r.workspaceTools == nil) {
		return errSearchAccount
	}
	if a.History {
		if a.Days != nil || fields["start"] != nil || fields["end"] != nil || r.SearchAsOf == 0 {
			return errSearchRange
		}
		a.Start = time.UnixMilli(0).UTC().Format(time.RFC3339)
		a.End = time.UnixMilli(r.SearchAsOf).Format(time.RFC3339Nano)
		return nil
	}
	if fields["start"] != nil || fields["end"] != nil {
		if from, to, err := a.window(); err != nil || searchMillis(from) >= searchMillis(to) || a.Days != nil {
			return errSearchRange
		}
		return nil
	}
	days := 30
	if a.Days != nil {
		days = *a.Days
	}
	if days < 1 || days > 31 || r.SearchAsOf == 0 {
		return errSearchRange
	}
	end := time.UnixMilli(r.SearchAsOf)
	a.Start = end.Add(-time.Duration(days) * 24 * time.Hour).Format(time.RFC3339Nano)
	a.End = end.Format(time.RFC3339Nano)
	return nil
}

// 收件时间的精度是毫秒。半开区间的两端都向上取整，保留区间内的每个整数毫秒。
func searchMillis(t time.Time) int64 {
	return t.Add(time.Millisecond - time.Nanosecond).UnixMilli()
}
