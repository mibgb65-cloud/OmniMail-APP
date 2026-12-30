package omniagent

import (
	"regexp"
	"strings"
)

// 自动承接只保留少量明确焦点；整封长答复引用过多邮件时，交由用户要求、一次检索或本地候选确认决定目标。
const maxAutoFocus = 8

var (
	cjkPromptRun = regexp.MustCompile(`[\p{Han}]+`)
	latinPrompt  = regexp.MustCompile(`[a-z0-9]+`)
	subjectNoise = []string{
		"跳转到", "切换到", "定位到", "请帮我", "帮我", "打开", "查看", "看看", "看一下",
		"定位", "找到", "找出", "读取", "显示", "跳转", "切换", "那封邮件", "这封邮件", "这些邮件",
		"那些邮件", "那封", "这封", "那些", "这些", "那组", "这组", "邮件", "原信", "原件",
		"关于", "有关", "一下", "那个", "这个", "回复", "转发", "需要", "哪些", "是否",
		"怎么", "如何", "什么", "时候", "内容", "情况", "问题", "能否", "可以", "麻烦",
		"给我", "发我", "告诉", "说明", "总结", "汇总", "整理", "对比", "比较", "检查",
		"确认", "处理", "删除", "归档", "标记", "已读", "未读", "重要", "紧急", "第一",
		"第二", "第三", "最后", "最早", "最新", "所有", "全部", "每封", "分别", "各自",
		"设置", "日历", "联系人", "收件箱", "发件箱", "页面", "窗口", "功能", "选项",
		"账户", "邮箱", "通知",
	}
	subjectNoiseSet = map[string]bool{}
	latinNoise      = map[string]bool{
		"about": true, "all": true, "and": true, "any": true, "are": true, "check": true,
		"compare": true, "confirm": true, "email": true, "find": true, "first": true, "for": true,
		"forward": true, "give": true, "how": true, "important": true, "in": true, "is": true,
		"jump": true, "last": true, "latest": true, "list": true, "locate": true, "mail": true,
		"me": true, "message": true, "my": true, "need": true, "needs": true, "on": true,
		"open": true, "or": true, "please": true, "reply": true, "show": true, "summarize": true,
		"summary": true, "tell": true, "that": true, "the": true, "these": true, "this": true,
		"those": true, "to": true, "urgent": true, "what": true, "when": true, "which": true,
		"who": true, "why": true,
	}
)

func init() {
	for _, word := range subjectNoise {
		subjectNoiseSet[word] = true
	}
}

func promptSubjectTerms(prompt string) []string {
	text := strings.ToLower(prompt)
	for _, word := range subjectNoise {
		text = strings.ReplaceAll(text, word, " ")
	}
	seen := map[string]bool{}
	var terms []string
	add := func(term string) {
		if term != "" && !subjectNoiseSet[term] && !seen[term] {
			seen[term] = true
			terms = append(terms, term)
		}
	}
	for _, run := range cjkPromptRun.FindAllString(text, -1) {
		runes := []rune(run)
		for size := 2; size <= 4 && size <= len(runes); size++ {
			for i := 0; i+size <= len(runes); i++ {
				add(string(runes[i : i+size]))
			}
		}
	}
	for _, term := range latinPrompt.FindAllString(text, -1) {
		if len(term) >= 2 && !latinNoise[term] {
			add(term)
		}
	}
	return terms
}

func subjectMatchesAny(label string, terms []string) bool {
	label = strings.ToLower(strings.TrimSpace(label))
	if label == "" || len(terms) == 0 {
		return false
	}
	for _, term := range terms {
		if isASCII(term) {
			if hasSubjectWord(label, term) {
				return true
			}
		} else if strings.Contains(label, term) {
			return true
		}
	}
	return false
}

func isASCII(text string) bool {
	for _, r := range text {
		if r > 127 {
			return false
		}
	}
	return true
}

func hasSubjectWord(label, word string) bool {
	for rest := label; ; {
		before, after, found := strings.Cut(rest, word)
		if !found {
			return false
		}
		left := len(before) == 0 || !isWordByte(before[len(before)-1]) || !isWordByte(word[0])
		right := len(after) == 0 || !isWordByte(after[0]) || !isWordByte(word[len(word)-1])
		if left && right {
			return true
		}
		rest = after
	}
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func mentionsSubject(prompt, subject string) bool {
	subject = strings.ToLower(strings.TrimSpace(subject))
	if subject == "" || strings.HasSuffix(subject, "…") {
		return false
	}
	return hasSubjectWord(strings.ToLower(prompt), subject)
}

func listNavigationPrompt(prompt string) bool {
	text := strings.ToLower(prompt)
	for _, word := range []string{
		"收件箱", "文件夹", "列表", "返回", "回到", "全部邮件", "搜索结果", "切换页面",
		"切换到", "切换", "页面", "日历", "联系人", "设置", "草稿箱", "已发送", "星标",
		"搜索", "筛选", "查找", "全部", "垃圾箱", "垃圾邮件", "发件箱", "归档", "未读", "标星",
		"inbox", "folder", "list", "sent", "drafts", "archive", "starred", "spam", "trash",
		"calendar", "contacts", "settings", "search", "filter", "back", "return",
	} {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

var (
	topicOrdinal = regexp.MustCompile(`第\s*[0-9一二三四五六七八九十]+\s*(?:封|条|份|篇|邮件|$|[^\p{Han}A-Za-z0-9])`)
	topicLast    = regexp.MustCompile(`(?:最后|最早|最新)(?:的)?(?:那|这)?(?:一)?封`)
)

// 整组或按序数追问时，保留旧候选清单，避免焦点被清空后模型失去对象。
func asksTopicGroup(prompt string) bool {
	text := strings.ToLower(prompt)
	for _, word := range []string{
		"这些", "这组", "那组", "这几封", "那几封", "这两封", "那两封", "那些", "它们", "几封", "哪几封",
		"分别", "各自", "逐封", "每封", "其中", "另一封", "全部", "所有",
	} {
		if strings.Contains(text, word) {
			return true
		}
	}
	return topicOrdinal.MatchString(text) || topicLast.MatchString(text)
}

// 用户只提到主题里的关键片段时，仅在上轮答复引用过的邮件中找唯一或少量候选。
func (prior *Run) partialSubjectRefs(cited map[string]bool, prompt string) map[string]bool {
	terms := promptSubjectTerms(prompt)
	if len(terms) == 0 || len(cited) == 0 {
		return nil
	}
	refs := map[string]bool{}
	for _, src := range prior.Progress.Sources {
		if src.Kind != "mail" || !cited[src.Ref] || !subjectMatchesAny(src.Label, terms) {
			continue
		}
		refs[src.Ref] = true
	}
	return refs
}
