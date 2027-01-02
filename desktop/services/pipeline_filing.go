package services

import (
	"encoding/json"
	"strings"
	"unicode"

	"omnimail/internal/config"
	"omnimail/internal/mailfolders"
	"omnimail/internal/profilemgr"
)

// 只使用已提交的位置和未读状态。归类提示只携带文件夹和邮箱短签，避免通过主题泄露验证码。
func (p *MailPipelineCoordinator) notifyFiled(sess *profilemgr.Session, account, folder string, ids []string) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	var path string
	if folder == "archive" {
		path = "归档"
		if settings.Language == "en-US" {
			path = "Archive"
		}
	} else {
		target, err := mailfolders.Lookup(sess.DB, account, folder)
		if err != nil {
			return
		}
		path = target.Path
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return
	}
	rows, err := sess.DB.QueryContext(sess.Ctx, `SELECT m.id,a.short_tag,m.otp_json<>''
 FROM messages m JOIN accounts a ON a.id=m.account_id
 WHERE m.account_id=? AND m.folder=? AND m.is_unread=1 AND m.id IN (SELECT value FROM json_each(?))
 ORDER BY m.received_at,m.rowid`, account, folder, string(raw))
	if err != nil {
		return
	}
	defer rows.Close()
	var pending []NotifyMailEvent
	for rows.Next() {
		var id, tag string
		var hasOTP bool
		if rows.Scan(&id, &tag, &hasOTP) != nil {
			return
		}
		pending = append(pending, NotifyMailEvent{
			ProfileID: sess.Meta.ID, AccountID: account, MailID: id, SessionContext: sess.Ctx,
			AccountTag: filingText(tag, 64), FiledTo: filingText(path, 160), Language: settings.Language,
			InAppOnly: hasOTP || !settings.ShowDesktopNotifications || settings.NotificationPermission != "granted",
		})
	}
	if rows.Err() != nil {
		return
	}
	for _, ev := range pending {
		if ev.FiledTo != "" {
			p.notifyIncoming(sess, ev)
		}
	}
}

func filingText(text string, limit int) string {
	text = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return ' '
		}
		return r
	}, text))
	runes := []rune(text)
	if len(runes) > limit {
		return "…" + string(runes[len(runes)-limit:])
	}
	return text
}
