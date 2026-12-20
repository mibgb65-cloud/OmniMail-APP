// Package enterprise 处理 263 邮箱账号可见的企业通讯录。
package enterprise

import (
	"errors"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	pinyin "github.com/mozillazg/go-pinyin"
)

const (
	MaxBytes   = 8 << 20
	MaxMembers = 10000
)

var (
	ErrSource  = errors.New("连接失败，请检查网络后重试。")
	ErrFormat  = errors.New("名单不完整，请稍后刷新。")
	ErrLimit   = errors.New("企业通讯录最多 8 MB、10000 条记录")
	ErrChanged = errors.New("企业通讯录已更新，请重新打开后再试")
	ErrAccount = errors.New("请选择当前工作空间的 263 邮箱")
	// ErrDirectoryDisabled 表示 263 企业通讯录联网同步已封停，仅保留本地缓存查询。
	ErrDirectoryDisabled = errors.New("为保护账号凭据，263 企业通讯录联网同步已停用；已缓存的本地目录仍可查看。")
)

type Member struct {
	Name       string   `json:"name"`
	Email      string   `json:"email"`
	Department string   `json:"department"`
	Title      string   `json:"title"`
	Mobile     string   `json:"mobile"`
	Phone      string   `json:"phone"`
	Fax        string   `json:"fax"`
	Pinyin     string   `json:"pinyin"`
	Blocked    bool     `json:"blocked"`
	Aliases    []string `json:"aliases,omitempty"`
}

type Snapshot struct {
	Members    []Member
	Skipped    int
	Duplicates int
}

func clean(value string, limit int) (string, bool) {
	value = strings.TrimSpace(value)
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > limit {
		return "", false
	}
	for _, ch := range value {
		if unicode.IsControl(ch) || unicode.Is(unicode.Bidi_Control, ch) || ch == utf8.RuneError {
			return "", false
		}
	}
	return value, true
}

func validEmail(email string) bool {
	user, domain, ok := strings.Cut(email, "@")
	if !ok || len(user) > 64 || len(email) > 254 || !strings.Contains(domain, ".") || strings.ContainsAny(email, "<>,;\"\\\r\n\t ") {
		return false
	}
	if _, ok = clean(email, 254); !ok {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email && parsed.Name == ""
}

func normalize(raw Member) (Member, bool) {
	email := strings.ToLower(strings.TrimSpace(raw.Email))
	if !validEmail(email) || len(raw.Aliases) > 4 {
		return Member{}, false
	}
	m := Member{Email: email}
	seen := map[string]bool{email: true}
	for _, addr := range raw.Aliases {
		addr = strings.ToLower(strings.TrimSpace(addr))
		if !validEmail(addr) {
			return Member{}, false
		}
		if !seen[addr] {
			m.Aliases = append(m.Aliases, addr)
			seen[addr] = true
		}
	}
	for _, f := range []struct {
		value  string
		target *string
		limit  int
	}{
		{raw.Name, &m.Name, 128}, {raw.Department, &m.Department, 1024}, {raw.Title, &m.Title, 128},
		{raw.Mobile, &m.Mobile, 64}, {raw.Phone, &m.Phone, 64}, {raw.Fax, &m.Fax, 64},
	} {
		value, ok := clean(f.value, f.limit)
		if !ok {
			return Member{}, false
		}
		*f.target = value
	}
	if m.Name == "" {
		m.Name, _, _ = strings.Cut(email, "@")
	}
	return m, true
}

func namePinyin(name string) string {
	words := pinyin.LazyPinyin(name, pinyin.NewArgs())
	if len(words) == 0 {
		return ""
	}
	var initials strings.Builder
	for _, word := range words {
		if word != "" {
			initials.WriteByte(word[0])
		}
	}
	return strings.Join(words, "") + " " + initials.String()
}

type collector struct {
	Snapshot
	seen map[string]bool
}

func (c *collector) add(raw Member) error {
	if len(c.Members)+c.Skipped+c.Duplicates >= MaxMembers {
		return ErrLimit
	}
	m, ok := normalize(raw)
	if !ok {
		c.Skipped++
		return nil
	}
	if c.seen[m.Email] {
		c.Duplicates++
		return nil
	}
	c.seen[m.Email] = true
	m.Pinyin = namePinyin(m.Name)
	c.Members = append(c.Members, m)
	return nil
}
