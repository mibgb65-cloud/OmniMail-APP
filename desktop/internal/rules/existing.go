package rules

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

func PreviewRule(db *sql.DB, r InboxRuleDTO) (RulePreviewResult, error) {
	NormalizeRuleDTO(&r)
	tx, err := db.Begin()
	if err != nil {
		return RulePreviewResult{}, err
	}
	defer tx.Rollback()
	result, _, err := matchExisting(tx, r, true)
	return result, err
}

func addresses(raw string) []string {
	var recipients []mailproto.EmailAddress
	_ = json.Unmarshal([]byte(raw), &recipients)
	out := make([]string, 0, len(recipients))
	for _, a := range recipients {
		out = append(out, a.Email)
	}
	return out
}

// 预览与执行共用账户范围、附件扩展名和地址匹配逻辑。
func matchExisting(tx *sql.Tx, r InboxRuleDTO, preview bool) (RulePreviewResult, []string, error) {
	res := RulePreviewResult{Samples: []RulePreviewSample{}}
	if err := checkMoveRule(tx, r, true); err != nil {
		return res, nil, err
	}
	query := `SELECT id,account_id,sender_name,sender_email,to_json,cc_json,subject,`
	body, exts := "''", "'[]'"
	for _, c := range r.Conditions {
		if c.Field == "body" {
			body = "body_text"
		}
		if c.Field == "attachment_ext" {
			exts = `(SELECT json_group_array(lower(ext)) FROM attachments WHERE message_id=m.id AND is_inline=0)`
		}
	}
	query += body + ",has_attachments," + exts + ` FROM messages m WHERE folder='inbox'`
	var args []any
	if r.AccountScope != "all" {
		query += " AND account_id=?"
		args = append(args, r.AccountScope)
	}
	var out EvalOutcome
	applyActionsToOutcome(&out, r.Actions)
	if mailfolders.IsCustom(out.OverrideFolder) {
		query += " AND remote_uid>0 AND remote_mailbox_id<>''"
	}
	rows, err := tx.Query(query+" ORDER BY received_at DESC", args...)
	if err != nil {
		return res, nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id, name, to, cc, files string
		var t ruleEvalTarget
		if err = rows.Scan(&id, &t.accountID, &name, &t.address, &to, &cc, &t.subject, &t.body, &t.hasAtt, &files); err != nil {
			return res, nil, err
		}
		t.sender = name + " " + t.address
		t.recipient = strings.Join(append(addresses(to), addresses(cc)...), " ")
		_ = json.Unmarshal([]byte(files), &t.attExts)
		if !matchRuleTarget(r, t) {
			continue
		}
		res.HitCount++
		if !preview {
			ids = append(ids, id)
		} else if len(res.Samples) < 5 {
			res.Samples = append(res.Samples, RulePreviewSample{ID: id, Subject: t.subject, SenderEmail: t.address})
		}
	}
	return res, ids, rows.Err()
}

func RunRuleNow(db *sql.DB, ruleID string) (int, error) {
	all, err := ListRules(db)
	if err != nil {
		return 0, err
	}
	for _, rule := range all {
		if rule.ID == ruleID {
			return runExisting(db, rule)
		}
	}
	return 0, apperr.New(apperr.CodeNotFound, "未找到指定的自动化规则")
}

func runExisting(db *sql.DB, r InboxRuleDTO) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	_, ids, err := matchExisting(tx, r, false)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	var out EvalOutcome
	applyActionsToOutcome(&out, r.Actions)
	if mailfolders.IsCustom(out.OverrideFolder) {
		if _, err = syncer.MoveMessagesTx(tx, ids, out.OverrideFolder); err != nil {
			return 0, err
		}
		out.OverrideFolder = ""
	}
	now := time.Now().UnixMilli()
	for _, id := range ids {
		if out.OverrideFolder != "" || out.MarkRead || out.MarkStarred {
			_, err = tx.Exec(`UPDATE messages SET folder=COALESCE(NULLIF(?,''),folder), is_unread=CASE WHEN ? THEN 0 ELSE is_unread END, is_starred=MAX(is_starred,?) WHERE id=?`, out.OverrideFolder, out.MarkRead, out.MarkStarred, id)
			if err != nil {
				return 0, err
			}
		}
		for _, lid := range out.AddLabelIDs {
			if _, err = tx.Exec(`INSERT OR IGNORE INTO message_labels(message_id,label_id) VALUES(?,?)`, id, lid); err != nil {
				return 0, err
			}
		}
		if _, err = tx.Exec(`INSERT INTO rule_hit_logs(rule_id,message_id,hit_at) VALUES(?,?,?)`, r.ID, id, now); err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return len(ids), nil
}
