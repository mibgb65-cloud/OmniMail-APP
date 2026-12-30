package omniagent

import (
	"context"
	"fmt"
	"slices"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

// 保存已完成的读取位置和片段摘要。继续任务时只从原来已核定的来源重新投影。
type readRecord struct {
	SubjectsOnly bool        `json:",omitempty"`
	LookupKey    string      `json:",omitempty"`
	Page         *searchPage `json:",omitempty"`
	Refs         []string    `json:",omitempty"`
	Repeated     bool        `json:",omitempty"`
	Workspace    bool        `json:",omitempty"`
	Hash         string
	First, End   int
	Matched      bool `json:",omitempty"`
}

// 主题清单可以直接引用。拟回复前仍要有原信节选或正文作为依据。
func (r *Run) subjectsOnly(ref string) bool {
	seen := false
	for _, record := range r.Reads {
		if slices.Contains(record.Refs, ref) {
			if !record.SubjectsOnly {
				return false
			}
			seen = true
		}
	}
	return seen
}

func (r *Run) rememberRead(call *ai.AgentCall, first int) {
	info := r.lastRead
	r.lastRead = readRecord{}
	switch call.Name {
	case "search_messages", "get_thread":
		info.First, info.End, info.Matched = first, len(r.Extra), call.Name == "search_messages"
	case "read_selected_mail", "read_automations":
	default:
		if !r.workspaceTools[call.Name].readOnly {
			return
		}
		info.Workspace = true
	}
	if r.Reads == nil {
		r.Reads = map[int]readRecord{}
	}
	info.Hash = digest(call.Result)
	r.Reads[r.Progress.Tools] = info
	call.Result = readMarker
}

func (r *Run) checkpoint() State {
	saved := r.State
	saved.Rounds = slices.Clone(r.Rounds)
	saved.Context = ""
	saved.Traces = nil
	index := 0
	for i, round := range r.Rounds {
		saved.Rounds[i].Text = ""
		if round.ReasoningContent != nil {
			saved.FreshProtocol = true
			saved.Rounds[i].ReasoningContent = nil
		}
		saved.Rounds[i].Calls = slices.Clone(round.Calls)
		for j := range round.Calls {
			call := &saved.Rounds[i].Calls[j]
			if call.Signature != "" {
				saved.FreshProtocol = true
				call.Signature = ""
			}
			if _, ok := saved.Reads[index]; ok {
				call.Result = readMarker
			}
			index++
		}
	}
	return saved
}

const readMarker = "[从已核对的来源恢复]"

func (rt Runtime) restoreReads(ctx context.Context, r *Run, s config.AppSettings) error {
	index := 0
	for _, round := range r.Rounds {
		for i := range round.Calls {
			c := &round.Calls[i]
			info, found := r.Reads[index]
			index++
			if !found || c.Result != readMarker {
				continue
			}
			child, cancel := context.WithTimeout(ctx, 10*time.Second)
			value, err := rt.projectRead(child, r, s, *c, info)
			cancel()
			if info.Workspace {
				c.Result = value
				if err != nil || digest(value) != info.Hash {
					c.Result = "上次读取的内容已变化或过期，请按需重新查询。"
					r.expireRead(index-1, info)
				}
				continue
			}
			if err != nil {
				return err
			}
			value = clip(ai.RedactOutgoingPrompt(value), 4000)
			if value == "" {
				value = "没有可用的内容。"
			}
			if digest(value) != info.Hash {
				return ErrScope
			}
			c.Result = value
		}
	}
	return nil
}

func (rt Runtime) projectRead(ctx context.Context, r *Run, s config.AppSettings, c ai.AgentCall, info readRecord) (string, error) {
	if info.Workspace {
		return rt.WorkspaceReads.load(rt.Session, r.ID, info.Hash), nil
	}
	a, src, err := r.parse(c)
	if err != nil {
		return "", err
	}
	if c.Name == "read_automations" {
		return a.inquiry().Read(ctx, rt.Session.DB)
	}
	if c.Name == "read_selected_mail" {
		return rt.read(ctx, r, s, a, src)
	}
	if info.First < 0 || info.First > info.End || info.End > len(r.Extra) {
		return "", ErrScope
	}
	if !info.Matched {
		a.Query = ""
	}
	if len(info.Refs) != 0 || info.Page != nil && info.Matched {
		return rt.searchParts(ctx, r, s, src, a.Query, info)
	}
	var parts []string
	for i := info.First; i < info.End; i++ {
		item := r.Extra[i]
		part, err := rt.mailPart(ctx, s, item.ID, a.Query)
		if err != nil || src.Account != "" && item.Account != src.Account {
			return "", ErrScope
		}
		parts = append(parts, fmt.Sprintf("S%d · %s", i+1, part))
	}
	return joinParts(parts), nil
}

// 仅撤回失效片段提供的引用资格，同一封信仍可由其他有效的正文或节选支撑。
func (r *Run) expireRead(index int, info readRecord) {
	delete(r.Reads, index)
	for _, ref := range info.Refs {
		valid := false
		for _, other := range r.Reads {
			if slices.Contains(other.Refs, ref) {
				valid = true
				break
			}
		}
		if !valid {
			for i, source := range r.Progress.Sources {
				if source.Ref == ref {
					r.Progress.Sources[i].Read = false
					break
				}
			}
		}
	}
}
