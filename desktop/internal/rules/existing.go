package rules

import (
	"database/sql"
	"omnimail/internal/conditions"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/automation"
	"omnimail/internal/mailfolders"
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

// 预览与执行共用账户范围、附件扩展名和地址匹配逻辑。
func matchExisting(tx *sql.Tx, r InboxRuleDTO, preview bool) (RulePreviewResult, []string, error) {
	res := RulePreviewResult{Samples: []RulePreviewSample{}}
	if err := checkMoveRule(tx, r, true); err != nil {
		return res, nil, err
	}
	query := `folder='inbox'`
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
	rows, err := conditions.Select(tx, r.Conditions, query+" ORDER BY received_at DESC", args...)
	if err != nil {
		return res, nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		message, loadErr := conditions.Read(tx, rows, r.Conditions)
		if loadErr != nil {
			return res, nil, loadErr
		}
		if !matchRuleTarget(r, message.Values) {
			continue
		}
		res.HitCount++
		if !preview {
			ids = append(ids, message.ID)
		} else if len(res.Samples) < 5 {
			res.Samples = append(res.Samples, RulePreviewSample{ID: message.ID, Subject: message.Parsed.Subject, SenderEmail: message.Parsed.Sender.Email})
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
		if _, err = automation.Record(tx, "rule_hit", id, "", r.ID, "", now, "rule_hit", "matched"); err != nil {
			return 0, err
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
