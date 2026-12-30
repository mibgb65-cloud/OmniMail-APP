package omniagent

import (
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/search"
)

// 当前任务固定检索条件。任务完成后仅在本次解锁期间按摘要取回条件。
type searchPage struct {
	Key, Query, Account string
	Start, End          string
	History             bool
	Alternatives        []termExpansion `json:",omitempty"`
	Count               int
	Next                string             `json:",omitempty"`
	Last                *search.LocalMatch `json:",omitempty"`
}

var errSearchPage = errors.New("请只传原 query 和该次搜索返回的 nextCursor 作为 cursor。")

func (r *Run) cursorPage(cursor string) *searchPage {
	if cursor == "" {
		return nil
	}
	if f := r.Followup; f != nil && f.Page != nil && f.Page.Next == cursor {
		return f.Page
	}
	for _, record := range r.Reads {
		if record.Page != nil && record.Page.Next == cursor {
			return record.Page
		}
	}
	return nil
}

func (r *Run) pageArguments(a arguments, fields map[string]jsontext.Value) (arguments, Source, error) {
	a.Query = searchKeywords(a.Query)
	p := r.cursorPage(a.Cursor)
	if len(fields) != 2 || p == nil || p.Last == nil || a.Query != p.Query {
		return a, Source{}, errSearchPage
	}
	a.Start, a.End, a.History, a.Alternatives = p.Start, p.End, p.History, p.Alternatives
	return a, Source{Account: p.Account}, nil
}

func (r *Run) preparePage(a arguments, lookup *search.LocalLookup) (*searchPage, *search.LocalMatch) {
	p := &searchPage{
		Query: a.Query, Account: lookup.AccountID, Start: a.Start, End: a.End,
		History: a.History, Alternatives: a.Alternatives,
	}
	var before *search.LocalMatch
	if prev := r.cursorPage(a.Cursor); prev != nil {
		before = prev.Last
	}
	lookup.Query, lookup.AnyTerms = searchTerms(lookup.Query, p.Alternatives)
	p.Key = digest([]any{p.Account, strings.ToLower(lookup.Query), lookup.AnyTerms, lookup.From, lookup.Until, before})
	return p, before
}

func (p *searchPage) cursor() string {
	return "pg_" + digest([]any{p.Key, p.Query, p.Last})[:20]
}

func (p *searchPage) summary() string {
	from, _, _ := strings.Cut(p.Start, "T")
	to, _, _ := strings.Cut(p.End, "T")
	period := from + " 至 " + to
	if p.History {
		period = "已同步历史至 " + to
	}
	return fmt.Sprintf("%s · 本页 %d 封", period, p.Count)
}

func (r *Run) searchProgress() any {
	p := r.LastSearch
	if p == nil && r.Followup != nil {
		p = r.Followup.Page
	}
	if p == nil {
		return nil
	}
	progress := map[string]any{"范围": p.summary(), "query": ai.RedactOutgoingPrompt(p.Query), "nextCursor": p.Next}
	if r.Elapsed > MaxActive-30*time.Second || r.lastSearchRepeated() {
		progress["提示"] = "优先汇总已核对的结果和未覆盖范围，避免重复调用。"
	}
	return progress
}

func (rt Runtime) keepPage(r *Run) string {
	p := r.LastSearch
	if p == nil && r.Followup != nil {
		p = r.Followup.Page
	}
	if p == nil || addressToken.MatchString(p.Query) || ai.RedactOutgoingPrompt(p.Query) != p.Query {
		return ""
	}
	data, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	rt.WorkspaceReads.put(rt.Session, r.Session, string(data))
	return digest(string(data))
}

func (rt Runtime) savedPage(r *Run) *searchPage {
	if r.PageHash == "" {
		return nil
	}
	raw := rt.WorkspaceReads.load(rt.Session, r.Session, r.PageHash)
	var p searchPage
	if digest(raw) != r.PageHash || json.Unmarshal([]byte(raw), &p) != nil {
		return nil
	}
	return &p
}

func (r *Run) lastSearchRepeated() bool {
	last := r.Reads[r.Progress.Tools-1]
	return last.Page != nil && last.Repeated
}

func (r *Run) searchSummary() string {
	last := r.Reads[r.Progress.Tools-1]
	text := "重复检索没有新增结果。最近一次检索范围为 " + last.Page.summary() + "。"
	for _, ref := range last.Refs {
		if r.readRef(ref) {
			text += " [" + ref + "]"
		}
	}
	return text
}

// 已提示复用但模型仍轮流提交查过的条件时，结束空转。新条件或新游标仍可执行。
func (r *Run) stalledSearch(res ai.AgentResponse) bool {
	if !r.lastSearchRepeated() || len(res.Calls) == 0 {
		return false
	}
	seen := make(map[string]bool)
	index := 0
	for _, round := range r.Rounds {
		for _, call := range round.Calls {
			if r.Reads[index].Page != nil {
				seen[r.callKey(call)] = true
			}
			index++
		}
	}
	for _, call := range res.Calls {
		if !seen[r.callKey(call)] {
			return false
		}
	}
	return true
}

// 相同范围、条件和翻页位置只查一次。空页也要记住，防止反复扫描邮箱。
func (r *Run) priorPage(page *searchPage) (readRecord, bool) {
	for _, record := range r.Reads {
		if record.Page != nil && record.Page.Key == page.Key {
			page.Last, page.Count = record.Page.Last, record.Page.Count
			if page.Last != nil {
				page.Next = page.cursor()
			}
			return readRecord{Refs: record.Refs, Repeated: true, Page: page}, true
		}
	}
	return readRecord{}, false
}
