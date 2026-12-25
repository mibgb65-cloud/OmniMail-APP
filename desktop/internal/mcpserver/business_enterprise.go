package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func workspacePreferencesSnapshot(settings config.AppSettings) map[string]any {
	return map[string]any{
		"language":                   settings.Language,
		"themePreference":            settings.ThemePreference,
		"density":                    settings.Density,
		"mailListStyle":              settings.MailListStyle,
		"composeDisplayMode":         settings.ComposeDisplayMode,
		"spamTrashPosition":          settings.SpamTrashPosition,
		"threadOrder":                settings.ThreadOrder,
		"showDesktopNotifications":   settings.ShowDesktopNotifications,
		"calendarReminders":          settings.CalendarReminders,
		"calendarCountdown":          settings.CalendarCountdown,
		"syncIntervalMinutes":        settings.SyncIntervalMinutes,
		"offlineRetentionDays":       settings.OfflineRetentionDays,
		"imapIdle":                   settings.ImapIdle,
		"defaultSendAccountId":       settings.DefaultSendAccountID,
		"lockReplyToOriginalAccount": settings.LockReplyToOriginalAccount,
		"undoSendSeconds":            settings.UndoSendSeconds,
		"autoAppendSignature":        settings.AutoAppendSignature,
		"autoReply":                  settings.AutoReply,
		"aiEnabled":                  settings.AiEnabled,
		"aiAutoSummarizeOnOpen":      settings.AiAutoSummarizeOnOpen,
		"aiRequireConfirmEachTime":   settings.AiRequireConfirmEachTime,
		"omniMemory":                 settings.OmniMemory,
		"aiPersonalMemory":           settings.AiPersonalMemory,
		"translationEnabled":         settings.TranslationEnabled,
		"translationProvider":        settings.TranslationProvider,
		"otpExtractEnabled":          settings.OtpExtractEnabled,
		"otpEngine":                  settings.OtpEngine,
		"blockRemoteImages":          settings.BlockRemoteImages,
		"phishingCheckEnabled":       settings.PhishingCheckEnabled,
		"attachmentCacheLimitGb":     settings.AttachmentCacheLimitGb,
		"knowledgeDirBound":          strings.TrimSpace(settings.AgentKnowledgeDir) != "",
		"mcpEnabled":                 settings.McpEnabled,
		"mcpPaused":                  settings.McpPaused,
	}
}

func allowedBusinessResourceNames(client ClientKeyDTO) []string {
	g := &GuardContext{Client: client}
	if client.internalAgent {
		g.InternalLease = &ephemeralLease{}
	}
	names := make([]string, 0, len(businessSources())+2)
	for _, source := range businessSources() {
		if canReadSource(g, source) {
			names = append(names, source.Name)
		}
	}
	if canReadSource(g, businessSource{Name: "enterprise_contacts"}) {
		names = append(names, "enterprise_contacts")
	}
	names = append(names, "preferences")
	return names
}

func readEnterpriseContactsPage(gctx *GuardContext, accountID, id, query string, pageInput readPageInput) (toolOutcome, error) {
	if !canReadSource(gctx, businessSource{Name: "enterprise_contacts"}) {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "当前连接缺少企业通讯录所需的读取权限（需 read_contacts）")
	}
	_, allowed, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	after, size, err := pageInput.resolve("enterprise_contacts")
	if err != nil {
		return toolOutcome{}, err
	}
	where, args := []string{"1=1"}, []any{}
	var ids []any
	for aid := range allowed {
		ids = append(ids, aid)
	}
	if accountID != "" {
		if _, ok := allowed[accountID]; !ok {
			return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "该邮箱未授权读取")
		}
		ids = []any{accountID}
	}
	if len(ids) == 0 {
		return toolOutcome{Data: map[string]any{"resource": "enterprise_contacts", "items": []any{}, "count": 0, "hasMore": false, "nextCursor": ""}, Summary: "读取企业通讯录 · 0 项"}, nil
	}
	where = append(where, "account_id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+")")
	args = append(args, ids...)
	if id != "" {
		where = append(where, "email=?")
		args = append(args, strings.ToLower(strings.TrimSpace(id)))
	}
	if query != "" {
		pat := "%" + escapeLike(query) + "%"
		where = append(where, "(name LIKE ? ESCAPE '\\' OR email LIKE ? ESCAPE '\\' OR department LIKE ? ESCAPE '\\' OR pinyin LIKE ? ESCAPE '\\' OR aliases LIKE ? ESCAPE '\\')")
		args = append(args, pat, pat, pat, pat, pat)
	}
	q := `SELECT account_id,email,name,department,title,mobile,phone,aliases FROM enterprise_members WHERE ` + strings.Join(where, " AND ") + ` ORDER BY account_id,email LIMIT ? OFFSET ?`
	rows, err := gctx.Session.DB.QueryContext(gctx.context(), q, append(args, size+1, after)...)
	if err != nil {
		return toolOutcome{}, err
	}
	defer rows.Close()
	items := make([]map[string]any, 0, size)
	hasMore := false
	for rows.Next() {
		if len(items) == size {
			hasMore = true
			break
		}
		var acc, email, name, dept, title, mobile, phone, aliases string
		if err := rows.Scan(&acc, &email, &name, &dept, &title, &mobile, &phone, &aliases); err != nil {
			return toolOutcome{}, err
		}
		var aliasList []string
		if strings.TrimSpace(aliases) != "" {
			_ = json.Unmarshal([]byte(aliases), &aliasList)
		}
		items = append(items, map[string]any{
			"accountId": acc, "email": email, "name": name, "department": dept,
			"title": title, "mobile": mobile, "phone": phone, "aliases": aliasList,
		})
	}
	if err := rows.Err(); err != nil {
		return toolOutcome{}, err
	}
	cursor := ""
	if hasMore {
		cursor = encodeReadCursor("enterprise_contacts", after+int64(len(items)))
	}
	return toolOutcome{
		Data:    map[string]any{"resource": "enterprise_contacts", "items": items, "count": len(items), "hasMore": hasMore, "nextCursor": cursor},
		Summary: fmt.Sprintf("读取企业通讯录 · %d 项", len(items)),
	}, nil
}
