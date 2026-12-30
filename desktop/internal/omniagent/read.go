package omniagent

import (
	"context"
	"fmt"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

func (rt Runtime) textSource(ctx context.Context, r *Run, s config.AppSettings, ref string, src Source) (string, error) {
	if src.Kind == "upload" {
		text, err := rt.uploadText(ctx, src)
		if err != nil {
			return "", err
		}
		r.markRead(ref)
		return text, nil
	}
	text, err := rt.read(ctx, r, s, arguments{Ref: ref}, src)
	if err == nil {
		r.markRead(ref)
	}
	return text, err
}

func (rt Runtime) read(ctx context.Context, r *Run, s config.AppSettings, a arguments, src Source) (string, error) {
	db := rt.Session.DB
	var text string
	var err error
	switch src.Kind {
	case "mail":
		text, err = ai.AgentMailText(ctx, db, s, src.ID, src.Sensitive && r.SensitiveApproved)
		if r.History && err == nil {
			history, e := ai.SelectedChat(ctx, db, s, src.ID, r.Prompt)
			if e != nil {
				return "", e
			}
			if history != "" {
				text += "\n此前问答：" + history
			}
		}
	case "contact":
		err = db.QueryRowContext(ctx, `SELECT json_object('姓名',name,'公司',company,'分组',json(groups_json),'VIP',is_vip) FROM contacts WHERE id=? AND source_account_id=? AND is_blocked=0`, src.ID, src.Account).Scan(&text)
	case "draft":
		err = db.QueryRowContext(ctx, `SELECT body_text FROM drafts WHERE id=? AND account_id=?`, src.ID, src.Account).Scan(&text)
	case "calendar":
		var start, end int64
		err = db.QueryRowContext(ctx, `SELECT start_at,end_at FROM calendar_events WHERE uid=? AND account_id=?`, src.ID, src.Account).Scan(&start, &end)
		text = time.UnixMilli(start).Format(time.RFC3339) + " — " + time.UnixMilli(end).Format(time.RFC3339)
	case "attachment", "knowledge":
		text, err = rt.material(ctx, r, a.Ref, src)
	case "upload":
		text, err = rt.uploadText(ctx, src)
	default:
		return "", ErrScope
	}
	if err != nil || !config.ValidAiText(text, 64000) {
		return "", ErrScope
	}
	chars := []rune(ai.RedactOutgoingPrompt(text))
	if a.Offset > len(chars) {
		return "", ErrScope
	}
	next := min(len(chars), a.Offset+3800)
	text = string(chars[a.Offset:next])
	if next < len(chars) {
		text += fmt.Sprintf("\n[仍有内容，下一页 offset=%d]", next)
	}
	return a.Ref + " · " + text, nil
}
