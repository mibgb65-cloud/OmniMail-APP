package omniagent

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/search"
)

func (rt Runtime) search(ctx context.Context, r *Run, s config.AppSettings, name string, a arguments, src Source) (string, error) {
	lookup := search.LocalLookup{AccountID: src.Account, Query: a.Query, AllAccounts: src.Account == "" && r.workspaceTools != nil}
	var before *search.LocalMatch
	var pageInfo *searchPage
	if name == "get_thread" {
		lookup.ThreadOf = src.ID
	} else {
		var err error
		lookup.Query, err = rt.localQuery(r, a.Query)
		if err != nil {
			return "", err
		}
		from, to, err := a.window()
		if err != nil {
			return "", err
		}
		lookup.From, lookup.Until = searchMillis(from), searchMillis(to)
		pageInfo, before = r.preparePage(a, &lookup)
		if cached, ok := r.priorPage(pageInfo); ok {
			result, err := rt.searchParts(ctx, r, s, src, a.Query, cached)
			if err == nil {
				r.lastRead, r.LastSearch = cached, pageInfo
			}
			return result, err
		}
	}

	// 先排除不可共享的邮件，再取最新五封。查询出错时整批丢弃，不留下没有依据的引用。
	const limit = 5
	var matches []Source
	var refs []string
	locations := make(map[string]search.LocalMatch)
scan:
	for {
		page, err := lookup.Recent(ctx, rt.Session.DB, before, limit+1)
		if err != nil {
			return "", err
		}
		for _, row := range page {
			mail, err := pinSource(ctx, rt.Session.DB, rt.Session.ProfileDir, s, Source{ID: row.ID, Account: src.Account, Kind: "mail", MatchTime: row.ReceivedAt, MatchFolder: row.Folder}, false)
			if err != nil || mail.Sensitive {
				continue
			}
			if len(refs) == limit {
				last := locations[refs[limit-1]]
				pageInfo.Last = &last
				pageInfo.Next = pageInfo.cursor()
				break scan
			}
			ref := r.mailRef(mail)
			if ref == "" {
				matches = append(matches, mail)
				ref = fmt.Sprintf("S%d", len(r.Extra)+len(matches))
			}
			locations[ref] = row
			refs = append(refs, ref)
			if len(refs) == limit && pageInfo == nil {
				break scan
			}
		}
		if len(page) < limit+1 {
			break
		}
		before = &page[len(page)-1]
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	info := readRecord{Refs: refs, Repeated: r.sameSearch(name, a, refs), Page: pageInfo}
	if pageInfo != nil {
		pageInfo.Count = len(refs)
	}
	// 先在局部副本上生成全部结果，某封邮件复核失败时不把其余来源写入任务。
	candidate := *r
	candidate.Extra = append(r.Extra, matches...)
	result, err := rt.searchParts(ctx, &candidate, s, src, a.Query, info)
	if err != nil {
		return "", err
	}
	for _, mail := range matches {
		r.addMailSource(rt, mail)
	}
	for _, ref := range refs {
		r.markRead(ref)
	}
	for ref, row := range locations {
		r.rememberMatch(ref, row.ReceivedAt, row.Folder)
	}
	r.lastRead = info
	if pageInfo != nil {
		r.LastSearch = pageInfo
	}
	return result, nil
}

func (r *Run) addMailSource(rt Runtime, mail Source) string {
	ref := fmt.Sprintf("S%d", len(r.Extra)+1)
	r.Extra = append(r.Extra, mail)
	r.Progress.Sources = append(r.Progress.Sources, agentharness.OmniSource{
		Ref: ref, Kind: "mail", ID: mail.ID, Label: rt.title(mail), AccountID: mail.Account,
	})
	return ref
}

func (r *Run) rememberMatch(ref string, at int64, folder string) {
	if strings.HasPrefix(ref, "M") {
		if r.MatchedAt == nil {
			r.MatchedAt = make(map[string]int64)
		}
		r.MatchedAt[ref] = at
		if folder != "" {
			if r.MatchedFolders == nil {
				r.MatchedFolders = make(map[string]string)
			}
			r.MatchedFolders[ref] = folder
		}
		return
	}
	n, err := strconv.Atoi(ref[1:])
	if err == nil && n > 0 && n <= len(r.Extra) {
		r.Extra[n-1].MatchTime = at
		if folder != "" {
			r.Extra[n-1].MatchFolder = folder
		}
	}
}

// 恢复时从原始编号重新投影。同一往来和旧版检查点沿用原来的截取规则。
func (rt Runtime) mailPart(ctx context.Context, s config.AppSettings, id, query string) (string, error) {
	var text string
	var err error
	if query != "" {
		text, err = ai.AgentMailExcerpt(ctx, rt.Session.DB, s, id, query)
	} else {
		text, err = ai.PrepareMailContext(ctx, rt.Session.DB, s, id, true, false)
		text = clip(ai.RedactOutgoingPrompt(text), 700)
	}
	return text, err
}

func joinParts(parts []string) string {
	if len(parts) == 0 {
		return "没有可共享的匹配结果。"
	}
	return strings.Join(parts, "\n")
}
