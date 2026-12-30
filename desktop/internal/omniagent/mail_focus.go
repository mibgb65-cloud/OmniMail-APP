package omniagent

import (
	"regexp"
	"strings"
)

const refSeparator = " → "

// 同一主题对应多封原信时，只从本次可重新核验的候选中选择，避免回退到无关的上一个话题。
func (prior *Run) subjectCandidates(matched map[string]bool) map[string]bool {
	refs := map[string]bool{}
	for _, src := range prior.Progress.Sources {
		if src.Kind == "mail" && matched[src.ID] {
			refs[src.Ref] = true
		}
	}
	if len(refs) != len(matched) {
		return nil
	}
	return refs
}

// 显式引用优先。兼容旧答复里没有括号的编号，避免从更长的英文单词或编号中截取。
var plainMailRef = regexp.MustCompile(`(?i)\b([sm][1-9][0-9]*)\b`)

func mailMentions(text string) map[string]bool {
	refs := map[string]bool{}
	for _, re := range []*regexp.Regexp{sourceMention, plainMailRef} {
		for _, match := range re.FindAllStringSubmatch(text, -1) {
			ref := strings.ToUpper(match[1])
			if ref[0] == 'S' || ref[0] == 'M' {
				refs[ref] = true
			}
		}
	}
	return refs
}

func hasMailCue(text string) bool {
	text = strings.ToLower(text)
	for _, word := range []string{
		"邮件", "这封", "那封", "看", "打开", "读", "正文", "内容", "主题", "发件", "收件",
		"时间", "日期", "附件", "回复", "转发", "跳转", "定位", "详情", "信息", "什么",
		"谁", "哪", "对比", "比较", "总结", "处理",
	} {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

// 显式引用只接受邮件编号；裸写编号还需在上文存在同名邮件，并有邮件语境，避免把产品型号或所选草稿当成邮件。
func explicitMailRefs(r, prior *Run, text string) (map[string]bool, bool) {
	refs := mailMentions(text)
	if len(refs) == 0 {
		return nil, false
	}
	bracket := sourceMention.MatchString(text)
	cue := bracket || hasMailCue(text) || len(refs) == 1 && strings.EqualFold(strings.TrimSpace(text), mapKeys(refs)[0])
	if !bracket && !cue {
		return nil, false
	}
	for ref := range refs {
		src, ok := prior.sourceByRef(ref)
		if bracket {
			if ok && src.Kind != "mail" {
				delete(refs, ref)
			}
			continue
		}
		if !ok || src.Kind != "mail" {
			delete(refs, ref)
		}
	}
	return refs, bracket || len(refs) > 0
}

func mapKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	return out
}

// 最近一轮点名的编号属于它的上一轮。按当时已保存的映射换算，再与实际核对过的邮件求交。
func (prior *Run) recentFocus(cited map[string]bool) map[string]bool {
	return prior.recentFocusFor(cited, "")
}

func (prior *Run) recentFocusFor(cited map[string]bool, prompt string) map[string]bool {
	checked := map[string]bool{}
	for _, item := range prior.Progress.Sources {
		if item.Kind == "mail" && item.Read {
			checked[item.Ref] = true
		}
	}
	if asksTopicGroup(prompt) {
		if len(cited) > 1 && len(cited) <= maxAutoFocus {
			return cited
		}
		if len(cited) == 0 && len(checked) > 1 && len(checked) <= maxAutoFocus {
			return checked
		}
		return nil
	}
	if prior.OpenedRef != "" {
		return map[string]bool{prior.OpenedRef: true}
	}
	if f := prior.Followup; f.aboutOne() && f.Clarified && len(f.Focus) == 1 {
		return map[string]bool{f.Focus[0]: true}
	}
	chosen := mailMentions(prior.Prompt)
	if prior.Followup != nil && len(chosen) > 0 {
		mapped := map[string]bool{}
		for old := range chosen {
			if ref := prior.Followup.currentRef(old); ref != "" {
				mapped[ref] = true
			}
		}
		chosen = mapped
	}
	if len(chosen) > 0 {
		for ref := range chosen {
			if !checked[ref] {
				delete(chosen, ref)
			}
		}
		if len(chosen) > 0 {
			return chosen
		}
	}
	if f := prior.Followup; f.aboutOne() && len(f.Focus) == 1 {
		return map[string]bool{f.Focus[0]: true}
	}
	if len(cited) > 0 {
		if len(cited) > maxAutoFocus {
			return nil
		}
		return cited
	}
	if len(checked) > maxAutoFocus {
		return nil
	}
	return checked
}

func (r *Run) knownMailRef(id string) string {
	if _, ok := r.mailByRef(id); ok {
		return id
	}
	for _, item := range r.Progress.Sources {
		if item.Kind == "mail" && item.ID == id {
			return item.Ref
		}
	}
	return ""
}

// 仅保存本次定位成功的资料编号，不把打开阅读区视为已授权向模型共享正文。
func (r *Run) recordOpenedMail(id string) {
	for _, item := range r.Progress.Sources {
		if item.Kind == "mail" && item.ID == id {
			r.OpenedRef = item.Ref
			if r.Followup != nil {
				r.Followup.Focus = []string{item.Ref}
			}
			return
		}
	}
}
