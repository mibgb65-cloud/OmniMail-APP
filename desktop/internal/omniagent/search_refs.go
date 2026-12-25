package omniagent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"omnimail/internal/config"
)

func (r *Run) mailRef(mail Source) string {
	for _, src := range r.Progress.Sources {
		if src.Kind == "mail" && src.AccountID == mail.Account && src.ID == mail.ID {
			return src.Ref
		}
	}
	return ""
}

func (r *Run) sourceByRef(ref string) (Source, bool) {
	if len(ref) < 2 {
		return Source{}, false
	}
	n, err := strconv.Atoi(ref[1:])
	if err != nil || n < 1 || strconv.Itoa(n) != ref[1:] {
		return Source{}, false
	}
	switch ref[0] {
	case 'M':
		if n <= len(r.Sources) {
			return r.Sources[n-1], true
		}
	case 'S':
		if n <= len(r.Extra) {
			return r.Extra[n-1], true
		}
	}
	return Source{}, false
}

func (r *Run) mailByRef(ref string) (Source, bool) {
	src, ok := r.sourceByRef(ref)
	return src, ok && src.Kind == "mail"
}

func (r *Run) sameSearch(name string, a arguments, refs []string) bool {
	if len(refs) == 0 {
		return false
	}
	index := 0
	for _, round := range r.Rounds {
		for _, call := range round.Calls {
			info, ok := r.Reads[index]
			index++
			if ok && name == call.Name && slices.Equal(refs, info.Refs) {
				var prior arguments
				if json.Unmarshal(call.Args, &prior) == nil && prior.Query == a.Query {
					return true
				}
			}
		}
	}
	return false
}

func (rt Runtime) searchParts(ctx context.Context, r *Run, s config.AppSettings, src Source, query string, info readRecord) (string, error) {
	var parts []string
	for _, ref := range info.Refs {
		mail, ok := r.mailByRef(ref)
		if !ok || src.Account != "" && mail.Account != src.Account {
			return "", ErrScope
		}
		if info.Repeated {
			parts = append(parts, ref+" · 与先前结果相同，请沿用已核实的节选。")
			continue
		}
		text, err := rt.mailPart(ctx, s, mail.ID, query)
		if err != nil {
			return "", err
		}
		visible := strings.ToLower(text)
		for _, term := range strings.Fields(strings.ToLower(query)) {
			if !strings.Contains(visible, term) {
				text += "\n部分关键词仅在未共享字段或节选外命中，请打开原信核对。"
				break
			}
		}
		parts = append(parts, fmt.Sprintf("%s · %s", ref, text))
	}
	return joinParts(parts), nil
}
