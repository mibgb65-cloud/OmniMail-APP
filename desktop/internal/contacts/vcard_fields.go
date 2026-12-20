package contacts

import (
	"database/sql"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/contactval"
)

const (
	// MaxVCardImportBytes 限制单次导入的 vCard 文本大小，避免外部文件无界读入。
	MaxVCardImportBytes = 10 << 20
	maxVCardNameRunes   = contactval.MaxNameRunes
	maxVCardOrgRunes    = contactval.MaxCompanyRunes
	maxVCardTitleRunes  = contactval.MaxTitleRunes
	maxVCardTelRunes    = contactval.MaxPhoneRunes
	maxVCardNoteRunes   = contactval.MaxNoteRunes
	maxVCardGroups      = 32
)

func ImportVCardContent(db *sql.DB, defaultAccountID, raw string) (VCardImportResult, error) {
	return ImportVCardIntoGroup(db, defaultAccountID, raw, "")
}

func normalizeImportEmail(value string) (string, bool) {
	return contactval.NormalizeEmail(value)
}

func sanitizeVCardText(value string, maxRunes int, allowNewlines bool) (string, bool) {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxRunes {
		return "", false
	}
	for _, r := range value {
		if allowNewlines && r == '\n' {
			continue
		}
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return strings.TrimSpace(value), true
}

func sanitizeVCardPhone(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", true
	}
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxVCardTelRunes {
		return "", false
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return "", false
	}
	return value, true
}

func hasVCardParam(params, key, value string) bool {
	for _, part := range strings.Split(params, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), key) &&
			strings.EqualFold(strings.TrimSpace(kv[1]), value) {
			return true
		}
	}
	return false
}

// sanitizeVCardTel 处理文本电话（含 vCard 转义）与标准 tel URI。
func sanitizeVCardTel(value string, isURI bool) (string, bool) {
	raw := strings.TrimSpace(value)
	lower := strings.ToLower(raw)
	if isURI || strings.HasPrefix(lower, "tel:") {
		if !strings.HasPrefix(lower, "tel:") {
			return "", false
		}
		uri := raw[4:]
		if decoded, err := url.PathUnescape(uri); err == nil {
			uri = decoded
		}
		parts := strings.Split(uri, ";")
		number := strings.TrimSpace(parts[0])
		if number == "" {
			return "", false
		}
		ext := ""
		for _, part := range parts[1:] {
			kv := strings.SplitN(part, "=", 2)
			if len(kv) == 2 && strings.EqualFold(strings.TrimSpace(kv[0]), "ext") {
				if v := strings.TrimSpace(kv[1]); v != "" {
					ext = v
				}
			}
		}
		if ext != "" {
			number += " ext " + ext
		}
		return sanitizeVCardPhone(number)
	}
	return sanitizeVCardPhone(unescapeVCard(raw))
}

func unescapeVCard(s string) string {
	return strings.NewReplacer(`\n`, "\n", `\,`, ",", `\;`, ";", `\\`, `\`).Replace(s)
}

func escapeVCard(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, s)
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, ",", `\,`, ";", `\;`).Replace(s)
}
