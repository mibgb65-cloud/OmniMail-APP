package omniagent

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/search"
)

// 只给通过参数校验的检索与读信生成复用键。游标、邮箱、字段和正文偏移均参与比较。
func (rt Runtime) lookupKey(r *Run, call ai.AgentCall) string {
	switch call.Name {
	case "get_message":
		var args struct {
			MailID        string
			Offset, Limit int
		}
		if json.Unmarshal(call.Args, &args) != nil {
			return ""
		}
		args.MailID = rt.canonicalMailID(r, args.MailID)
		if args.Limit == 0 {
			args.Limit = TextPageSize
		}
		return digest([]any{call.Name, args})
	case "read_thread":
		var args struct {
			ID, Cursor string
			PageSize   int
		}
		if json.Unmarshal(call.Args, &args) != nil {
			return ""
		}
		args.ID = rt.canonicalMailID(r, args.ID)
		if args.PageSize == 0 {
			args.PageSize = ThreadPageSize
		}
		return digest([]any{call.Name, args})
	case "search_mailbox":
		var args struct {
			search.MailboxFilter
			AccountID, Folder, Order, View, Cursor, Query string
			PageSize                                      int
		}
		if json.Unmarshal(call.Args, &args) != nil {
			return ""
		}
		query, err := mailboxKeywords(args.Query)
		if err != nil {
			return ""
		}
		var terms []string
		for _, token := range strings.Fields(query) {
			if from := search.ParseKeywordOperators(token).From; from != "" && args.Sender == "" {
				args.Sender = from
			} else {
				terms = append(terms, search.FoldMailboxTerm(token))
			}
		}
		if args.Normalize() != nil {
			return ""
		}
		slices.Sort(terms)
		args.Query = strings.Join(slices.Compact(terms), " ")
		if args.Folder == "all" {
			args.Folder = ""
		}
		if args.Order == "desc" {
			args.Order = ""
		}
		if args.View == "snippets" {
			args.View = ""
		}
		if args.View == "" && args.PageSize == MailSnippetPageSize {
			args.PageSize = 0
		}
		return digest([]any{call.Name, args})
	}
	return ""
}

// 只复用本轮已经授权且仍可恢复的结果。任何工作空间写入都可能改变检索集合。
func (rt Runtime) cachedLookup(r *Run, key string) (readRecord, string) {
	if key == "" {
		return readRecord{}, ""
	}
	for i := r.Progress.Tools - 1; i >= 0; i-- {
		if i >= len(r.Traces) {
			break
		}
		step := r.Traces[i]
		tool, ok := r.workspaceTools[step.ToolName]
		if step.ToolName == "request_input" || ok && !tool.readOnly {
			break
		}
		record, ok := r.Reads[i]
		if !ok || record.LookupKey != key || record.Repeated {
			continue
		}
		value := rt.WorkspaceReads.load(rt.Session, r.ID, record.Hash)
		if value != "" && digest(value) == record.Hash {
			record.Repeated = true
			return record, value
		}
	}
	return readRecord{}, ""
}

// 主题与来源一一对应，直接携带实际编号，长清单无需靠上下文中的邮件 ID 再次查找。
func mailboxResult(value string, refs []string) (string, string) {
	var page map[string]any
	if json.Unmarshal([]byte(value), &page) != nil {
		return value, "已完成"
	}
	items, _ := page["items"].([]any)
	if page["view"] == "subjects" {
		if page["subjectShared"] == false {
			return value, "未开启主题共享"
		}
		if len(items) == len(refs) {
			for i, ref := range refs {
				if row, ok := items[i].(map[string]any); ok {
					row["ref"] = ref
				}
			}
			if raw, err := json.Marshal(page); err == nil {
				value = string(raw)
			}
		}
	}
	if page["complete"] == true {
		return value, fmt.Sprintf("本页 %d 封 · 当前范围已查完", len(items))
	}
	return value, fmt.Sprintf("本页 %d 封 · 可继续翻页", len(items))
}

func reuseLookup(value string, refs []string) string {
	var page map[string]any
	_ = json.Unmarshal([]byte(value), &page)
	result := map[string]any{"notice": "已复用相同条件的结果，请直接使用前面的资料，避免重复请求。", "refs": refs}
	for _, field := range []string{"nextCursor", "nextOffset", "hasMore", "complete", "count", "subjectShared"} {
		if v, ok := page[field]; ok {
			result[field] = v
		}
	}
	data, _ := json.Marshal(result)
	return string(data)
}

// 模型已经收到复用提示，又整批请求此前看过的结果时，直接用已有证据回答。
func (e *execution) stalledLookup(result ai.AgentResponse) bool {
	r := e.run
	last := r.Reads[r.Progress.Tools-1]
	if !last.Repeated || last.LookupKey == "" {
		return false
	}
	for _, call := range result.Calls {
		if _, value := e.cachedLookup(r, e.lookupKey(r, call)); value == "" {
			return false
		}
	}
	return true
}
