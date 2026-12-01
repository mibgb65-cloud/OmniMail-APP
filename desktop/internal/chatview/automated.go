package chatview

import (
	"database/sql"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
	"omnimail/internal/mailproto"
)

var (
	reBulkHeaders = regexp.MustCompile(`(?im)^(?:list-unsubscribe|list-id|feedback-id|x-campaign|x-mailgun-variables|x-sg-eid)\s*:|^precedence\s*:\s*(?:bulk|list|junk)|^auto-submitted\s*:\s*auto-`)
	reAutoLocal   = regexp.MustCompile(`(?i)(?:^|[-_.+])(noreply|no-reply|donotreply|mailer-daemon|postmaster|bounces?|notifications?|notify|newsletters?|updates?|alerts?|digest|editorpicks|breakingnews|nytdirect|billing|invoices?|receipts?|renewals?|security|verify|verification|marketing|promotions?|promo|offers|deals|automated|system|robot)(?:$|[-_.+])`)
	reAutoSubdom  = regexp.MustCompile(`(?i)@(?:e|em|mail|email|news|newsletter|notifications?|notify|alerts?|updates?|bounces?|marketing|promo|accountprotection)\.[a-z0-9.-]+$`)
	reUnsubFooter = regexp.MustCompile(`(?i)\b(?:unsubscribe|opt\s+out\s+of|manage\s+your\s+email\s+settings|manage\s+preferences|view\s+in\s+browser|trouble\s+viewing\s+this\s+email)\b|取消订阅|退订|管理邮件偏好|在浏览器中查看`)
	reHTMLTagHint = regexp.MustCompile(`(?is)<\s*(?:!doctype|html|head|body|style|table|div|p|br|span|img|a)\b`)
	reAngleURL    = regexp.MustCompile(`<\s*(https?://[^>\s]+)\s*>`)
	reRichLayout  = regexp.MustCompile(`(?is)<\s*(?:img|table|svg|picture|video)\b|background-image\s*:`)
)

func ensurePeerOverridesTable(db *sql.DB) {
	if db == nil {
		return
	}
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS chat_peer_overrides (
		peer_key   TEXT PRIMARY KEY,
		kind       TEXT NOT NULL,
		updated_at INTEGER NOT NULL
	)`)
}

func loadPeerOverrides(db *sql.DB) map[string]string {
	out := make(map[string]string)
	if db == nil {
		return out
	}
	ensurePeerOverridesTable(db)
	rows, err := db.Query(`SELECT peer_key, kind FROM chat_peer_overrides`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k, kind string
		if rows.Scan(&k, &kind) == nil && (kind == "direct" || kind == "automated") {
			out[k] = kind
		}
	}
	return out
}

func SetPeerCategoryOverride(db *sql.DB, peerKey, category string) error {
	key := strings.TrimSpace(peerKey)
	cat := strings.ToLower(strings.TrimSpace(category))
	if key == "" {
		return apperr.New(apperr.CodeInvalidInput, "对话标识不能为空")
	}
	ensurePeerOverridesTable(db)
	if cat == "" || cat == "auto" {
		_, err := db.Exec(`DELETE FROM chat_peer_overrides WHERE peer_key = ?`, key)
		return err
	}
	if cat != "direct" && cat != "automated" {
		return apperr.New(apperr.CodeInvalidInput, "无效的会话分类")
	}
	_, err := db.Exec(`
		INSERT INTO chat_peer_overrides(peer_key, kind, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(peer_key) DO UPDATE SET kind = excluded.kind, updated_at = excluded.updated_at
	`, key, cat, time.Now().UnixMilli())
	return err
}

func isAutomatedMailSignal(senderEmail, rawHeaders, bodyText, bodyHTML string) bool {
	low := strings.ToLower(strings.TrimSpace(senderEmail))
	if contacts.IsAutomatedAddress(low) {
		return true
	}
	if at := strings.IndexByte(low, '@'); at > 0 {
		if reAutoLocal.MatchString(low[:at]) || reAutoSubdom.MatchString(low[at:]) {
			return true
		}
	}
	if rawHeaders != "" && reBulkHeaders.MatchString(rawHeaders) {
		return true
	}
	sample := bodyText
	if len(sample) > 6000 {
		sample = sample[len(sample)-6000:]
	}
	if reUnsubFooter.MatchString(sample) {
		return true
	}
	if bodyHTML != "" {
		tail := bodyHTML
		if len(tail) > 12000 {
			tail = tail[len(tail)-12000:]
		}
		if reUnsubFooter.MatchString(tail) {
			return true
		}
	}
	return false
}

func resolveFinalConvKind(
	peerKey, baseKind string, contact *contactProfile,
	hasOutgoing, hasAutoSignal bool, overrides map[string]string,
) (string, string) {
	if baseKind == "group" {
		return "group", ""
	}
	if ov, ok := overrides[peerKey]; ok {
		return ov, ov
	}
	if contact != nil && (contact.vip || contact.userEdited) {
		return "direct", ""
	}
	if hasOutgoing {
		return "direct", ""
	}
	if hasAutoSignal || baseKind == "automated" {
		return "automated", ""
	}
	return "direct", ""
}

func cleanChatParagraphLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	if reHTMLTagHint.MatchString(trimmed) {
		trimmed = strings.TrimSpace(mailproto.StripHTMLToText(trimmed))
	}
	cleaned := strings.TrimSpace(reAngleURL.ReplaceAllString(trimmed, ""))
	if cleaned != "" {
		trimmed = cleaned
	} else {
		trimmed = reAngleURL.ReplaceAllString(trimmed, "$1")
	}
	return strings.Join(strings.Fields(trimmed), " ")
}

func cleanChatPreview(snippet, bodyText, bodyHTML string, cleanParas []string) string {
	for _, p := range cleanParas {
		if c := cleanChatParagraphLine(p); c != "" && !strings.HasPrefix(strings.ToLower(c), "http") {
			return truncateRunes(c, 110)
		}
	}
	for _, cand := range []string{snippet, bodyText, mailproto.StripHTMLToText(bodyHTML)} {
		if c := cleanChatParagraphLine(cand); c != "" {
			return truncateRunes(c, 110)
		}
	}
	return ""
}

func shouldPreferRichHTML(bodyHTML string, rawParas []string, hasRemoteImages bool, convKind string) bool {
	if strings.TrimSpace(bodyHTML) == "" {
		return false
	}
	if convKind == "automated" || hasRemoteImages || reRichLayout.MatchString(bodyHTML) {
		return true
	}
	angleLinks := 0
	for _, p := range rawParas {
		if reAngleURL.MatchString(p) {
			angleLinks++
			if angleLinks >= 2 {
				return true
			}
		}
	}
	return false
}

func truncateRunes(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit]) + "…"
}
