package chatview

import (
	"database/sql"
	"regexp"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailsignal"
)

var reAngleURL = regexp.MustCompile(`<\s*(https?://[^>\s]+)\s*>`)

func loadPeerOverrides(db *sql.DB) map[string]string {
	out := make(map[string]string)
	if db == nil {
		return out
	}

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

func shouldPreferRichHTML(bodyHTML string, rawParas []string, hasRemoteImages bool, convKind string, hasDigest, richLayout bool) bool {
	if strings.TrimSpace(bodyHTML) == "" {
		return false
	}
	if convKind == "automated" || hasRemoteImages || richLayout || (!hasDigest && mailsignal.HasRichLayout(bodyHTML)) {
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
