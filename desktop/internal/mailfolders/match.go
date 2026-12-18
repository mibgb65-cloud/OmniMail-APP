package mailfolders

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"omnimail/internal/mailproto"
)

// 名称按完整词组比较。英文保留词边界，中文允许在连续文本中匹配。
func filingText(s string) string {
	s = strings.ToLower(norm.NFKC.String(s))
	var text strings.Builder
	text.Grow(len(s) + 2)
	inWord, han := false, false
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			inWord = false
			continue
		}
		// “项目Atlas进度”与“项目 Atlas 进度”应命中同一个英文目录。
		isHan := unicode.Is(unicode.Han, r)
		if !inWord || han != isHan {
			text.WriteByte(' ')
		}
		text.WriteRune(r)
		inWord, han = true, isHan
	}
	text.WriteByte(' ')
	return text.String()
}

func folderPhrase(name string) string {
	text := strings.TrimSpace(filingText(name))
	if utf8.RuneCountInString(text) < 2 || strings.IndexFunc(text, unicode.IsLetter) < 0 {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(text)
	last, _ := utf8.DecodeLastRuneInString(text)
	if first < 128 {
		text = " " + text
	}
	if last < 128 {
		text += " "
	}
	return text
}

func previewBody(text, html string) string {
	// 限制扫描长度，避免在收信事务内重复处理大型 HTML。
	text = text[:min(len(text), 16384)]
	html = html[:min(len(html), 32768)]
	parts, _, _ := mailproto.StripQuotedMailBody(text, html)
	return strings.Join(parts, " ")
}

// Match 会优先使用主题，其次是正文。同名子目录借助父目录区分，平分时留在原处。
func Match(folders []Folder, subject, text, html string) (Folder, string) {
	if len(folders) == 0 {
		return Folder{}, ""
	}
	headline := filingText(subject)
	body := filingText(previewBody(text, html))
	best := 0
	var chosen Folder
	reason := ""
	ambiguous := false
	for _, folder := range folders {
		if !folder.Present || !folder.Selectable || !IsCustom(folder.ID) {
			continue
		}
		parts := []string{folder.Path}
		if folder.Delimiter != "" {
			parts = strings.Split(folder.Path, folder.Delimiter)
		}
		phrase := folderPhrase(parts[len(parts)-1])
		if phrase == "" {
			continue
		}
		score := 0
		source := "body"
		if strings.Contains(headline, phrase) {
			score = 4
			source = "subject"
		}
		if strings.Contains(body, phrase) {
			score++
		}
		if score == 0 {
			continue
		}
		if len(parts) > 1 {
			parent := folderPhrase(parts[len(parts)-2])
			if parent != "" && parent != phrase && (strings.Contains(headline, parent) || strings.Contains(body, parent)) {
				score += 2
			}
		}
		if score > best {
			best, chosen, reason, ambiguous = score, folder, source, false
		} else if score == best {
			ambiguous = true
		}
	}
	if ambiguous {
		return Folder{}, ""
	}
	return chosen, reason
}
