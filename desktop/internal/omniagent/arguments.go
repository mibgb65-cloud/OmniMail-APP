package omniagent

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

type arguments struct {
	Section   string `json:"section"`
	TaskID    string `json:"taskId"`
	Revision  int    `json:"revision"`
	Changes   string `json:"changes"`
	Title     string `json:"title"`
	Ref       string `json:"ref"`
	Query     string `json:"query"`
	Days      *int   `json:"days,omitempty"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Requested string `json:"requested"`
	Minutes   int    `json:"minutes"`
	Offset    int    `json:"offset"`
	Body      string `json:"body"`
	Question  string `json:"question"`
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
	if json.Unmarshal(c.Args, &a) != nil {
		return a, src, errArguments
	}
	if !config.ValidAiText(a.Body, 8000) || !config.ValidAiText(a.Question, 500) || a.Offset < 0 || a.Offset > 64000 && c.Name != "read_automations" {
		return a, src, errArguments
	}
	switch c.Name {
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
		if err := r.searchDefaults(&a, values); err != nil || a.Ref == "" {
			return a, src, err
		}
	}
	for i, s := range r.Sources {
		if i < len(r.Progress.Sources) && r.Progress.Sources[i].Ref == a.Ref {
			if c.Name == "search_messages" && s.Account == "" {
				return a, src, errSearchAccount
			}
			return a, s, nil
		}
	}
	return a, src, errReference
}

func (r *Run) searchDefaults(a *arguments, fields map[string]jsontext.Value) error {
	a.Query = searchKeywords(a.Query)
	if a.Query == "" || !config.ValidAiText(a.Query, 100) {
		return errSearchQuery
	}
	if fields["ref"] == nil {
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

// 英文姓名与中文主题常连写。先把实际拆分的关键词展示在授权卡上，再按同一组词检索。
func searchKeywords(raw string) string {
	if !config.ValidAiText(raw, 100) {
		return ""
	}
	raw = strings.Join(strings.Fields(strings.ReplaceAll(raw, `"`, "")), " ")
	return splitSearchKeywords(raw, 100)
}

func splitSearchKeywords(raw string, limit int) string {
	var query strings.Builder
	var prev rune
	for _, ch := range raw {
		if unicode.Is(unicode.Latin, prev) && unicode.Is(unicode.Han, ch) ||
			unicode.Is(unicode.Han, prev) && unicode.Is(unicode.Latin, ch) {
			query.WriteByte(' ')
		}
		query.WriteRune(ch)
		prev = ch
	}
	if utf8.RuneCountInString(query.String()) > limit {
		return raw
	}
	return query.String()
}

// 操作符的值是完整的地址、标签或目录。只拆分自由关键词中的中英文边界。
func mailboxKeywords(query string) (string, error) {
	terms := strings.Fields(query)
	for i, term := range terms {
		if !strings.ContainsAny(term, ":@") {
			terms[i] = splitSearchKeywords(strings.ReplaceAll(term, `"`, ""), 1024)
		}
	}
	normalized := strings.TrimSpace(strings.Join(terms, " "))
	if normalized == "" && len(terms) != 0 {
		return "", errArguments
	}
	return normalized, nil
}
