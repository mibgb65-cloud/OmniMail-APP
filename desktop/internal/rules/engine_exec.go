package rules

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/mailproto"
)

type EvalOutcome struct {
	OverrideFolder string
	MarkRead       bool
	MarkStarred    bool
	AddLabelIDs    []string
	HitRuleIDs     []string
}

type ruleEvalTarget struct {
	accountID string
	sender    string
	address   string
	subject   string
	recipient string
	body      string
	hasAtt    bool
	attExts   []string
}

func EvaluateOnIncoming(tx *sql.Tx, accountID string, parsed *mailproto.ParsedEmail) EvalOutcome {
	return EvaluateForSource(tx, accountID, parsed, true)
}

func EvaluateForSource(tx *sql.Tx, accountID string, parsed *mailproto.ParsedEmail, incremental bool) EvalOutcome {
	var out EvalOutcome
	if tx == nil || parsed == nil {
		return out
	}
	rows, err := tx.Query(`
		SELECT id, match_mode, account_scope, conditions_json, actions_json, stop_matching
		FROM inbox_rules WHERE enabled = 1 ORDER BY priority ASC, updated_at ASC
	`)
	if err != nil {
		return out
	}
	var loaded []InboxRuleDTO
	for rows.Next() {
		var r InboxRuleDTO
		var condJ, actJ string
		var stopInt int
		if rows.Scan(&r.ID, &r.MatchMode, &r.AccountScope, &condJ, &actJ, &stopInt) == nil {
			r.StopMatching = stopInt != 0
			_ = json.Unmarshal([]byte(condJ), &r.Conditions)
			_ = json.Unmarshal([]byte(actJ), &r.Actions)
			loaded = append(loaded, r)
		}
	}
	_ = rows.Close()

	var recips, exts []string
	for _, a := range append(append([]mailproto.EmailAddress{}, parsed.To...), parsed.Cc...) {
		recips = append(recips, a.Email)
	}
	for _, att := range parsed.Attachments {
		if !att.IsInline {
			exts = append(exts, strings.ToLower(att.Ext))
		}
	}
	target := ruleEvalTarget{
		accountID: accountID,
		address:   parsed.Sender.Email,
		sender:    parsed.Sender.Name + " " + parsed.Sender.Email,
		subject:   parsed.Subject,
		recipient: strings.Join(recips, " "),
		body:      parsed.BodyText,
		hasAtt:    len(exts) > 0,
		attExts:   exts,
	}

	for _, r := range loaded {
		if !matchRuleTarget(r, target) || checkMoveRule(tx, r, incremental) != nil {
			continue
		}
		out.HitRuleIDs = append(out.HitRuleIDs, r.ID)
		applyActionsToOutcome(&out, r.Actions)
		if r.StopMatching {
			break
		}
	}
	return out
}

func RecordRuleHits(db *sql.DB, msgID string, ruleIDs []string) {
	nowMs := time.Now().UnixMilli()
	for _, rid := range ruleIDs {
		_, _ = db.Exec(`INSERT INTO rule_hit_logs(rule_id, message_id, hit_at) VALUES (?, ?, ?)`, rid, msgID, nowMs)
	}
}
