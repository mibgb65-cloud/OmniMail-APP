package content

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

// 搜索索引可能取自 HTML 或纯文本部分，客户端还会重排空白字符。
func MatchesText(previous, plain, markup string) bool {
	text := compact(previous)
	if text == "" || matchesIndexText(text, compact(plain)) {
		return true
	}
	if markup == "" || len(markup) > 16<<20 {
		return false
	}
	// 按 HTML 节点取文字，避免把条件注释、样式或脚本内容当作正文。
	reader := html.NewTokenizer(strings.NewReader(markup))
	var visible strings.Builder
	for {
		switch reader.Next() {
		case html.ErrorToken:
			return matchesIndexText(text, compact(visible.String()))
		case html.StartTagToken:
			name, _ := reader.TagName()
			switch strings.ToLower(string(name)) {
			case "script", "style", "title":
				reader.Next()
			}
		case html.TextToken:
			visible.Write(reader.Text())
		}
	}
}

func compact(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '\u200b' {
			return -1
		}
		return r
	}, text)
}

func matchesIndexText(index, original string) bool {
	if original == index {
		return true
	}
	// Foxmail 旧索引会用问号或私用区码位保存部分表情。仅容许原文对应位置为
	// 补充平面字符或替换字符，且两端其余字符逐一相等，不能忽略数字或符号差异。
	matched, replaced := 0, 0
	for _, r := range index {
		if original == "" {
			return false
		}
		other, n := utf8.DecodeRuneInString(original)
		original = original[n:]
		if r == other {
			matched++
			continue
		}
		if (r != '?' && !unicode.In(r, unicode.Co)) || (other <= 0xffff && other != utf8.RuneError) {
			return false
		}
		replaced++
	}
	return original == "" && matched >= 64 && replaced*20 <= matched
}

// 查到信封不代表拿到了邮件。允许仅有附件或内嵌图片的邮件，拒绝只有文件名或缺少内容的副本。
func CompleteParts(p *mailproto.ParsedEmail, expected int) bool {
	if p == nil || p.MIMEIncomplete || len(p.Attachments) < expected || len(p.Attachments) > 4096 {
		return false
	}
	if len(p.Attachments) == 0 && compact(p.BodyText) == "" && strings.TrimSpace(p.RawICS) == "" && !hasHTMLBody(p.BodyHTML) {
		return false
	}
	required := security.ExtractHTMLReferencedCIDs(p.BodyHTML)
	for _, part := range p.Attachments {
		if part.Truncated || len(part.Data) == 0 || len(part.Data) > 50<<20 {
			return false
		}
		delete(required, security.NormalizeContentID(part.ContentID))
	}
	return len(required) == 0
}

// 纯图片邮件也有可显示的正文。沿用阅读页的净化规则，外链图片只保留占位符。
func hasHTMLBody(markup string) bool {
	clean, remote := security.SanitizeMailHTML(markup, nil)
	if compact(mailproto.StripHTMLToText(clean)) != "" {
		return true
	}
	reader := html.NewTokenizer(strings.NewReader(clean))
	for {
		switch reader.Next() {
		case html.ErrorToken:
			return false
		case html.StartTagToken, html.SelfClosingTagToken:
			name, more := reader.TagName()
			if string(name) != "img" {
				continue
			}
			for more {
				key, value, next := reader.TagAttr()
				if string(key) == "src" && strings.HasPrefix(string(value), "data:image/") || remote && string(key) == "data-omnimail-src" {
					return true
				}
				more = next
			}
		}
	}
}
