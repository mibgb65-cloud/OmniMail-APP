package syncer

import (
	"database/sql"
	"omnimail/internal/followup"
	"omnimail/internal/mailfolders"
)

func applyIngestRules(tx *sql.Tx, in IngestInput, id string, d PreIngestDecision, now int64, smart bool) error {
	if smart {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO automation_filed(message_id) VALUES (?)`, id); err != nil {
			return err
		}
	}
	for _, rule := range d.HitRuleIDs {
		if _, err := tx.Exec(`INSERT INTO rule_hit_logs(rule_id,message_id,hit_at) VALUES(?,?,?)`, rule, id, now); err != nil {
			return err
		}
	}
	if in.Source != IngestSourceIncremental || (in.Folder != "inbox" && in.Folder != "sent") || in.RemoteUID == 0 || in.RemoteMsgID != "" || !mailfolders.IsCustom(d.OverrideFolder) {
		return nil
	}
	if err := mailfolders.CheckTarget(tx, in.AccountID, d.OverrideFolder); err != nil {
		return err
	}
	return enqueueMessageOps(tx, []string{id}, "move", d.OverrideFolder)
}

// 回填会复用收件规则。保留历史归类结果，避免其标签变化启动后台任务。
func insertIngestedLabels(tx *sql.Tx, in IngestInput, id string, rows []preparedAttachmentRow, names []string, d PreIngestDecision, now int64, incremental bool) error {
	quiet := !incremental && (len(d.AddLabelIDs) > 0 || in.Folder == "sent")
	if quiet {
		if _, err := tx.Exec(`INSERT INTO automation_quiet VALUES ('history')`); err != nil {
			return err
		}
	}
	if in.Folder == "sent" {
		if err := followup.ClearSyncedReply(tx, in.AccountID, in.Parsed.InReplyTo, in.Parsed.Subject); err != nil {
			return err
		}
	}
	if err := insertIngestedAuxRows(tx, id, in.Parsed, rows, names, d.AddLabelIDs, now); err != nil {
		return err
	}
	if quiet {
		_, err := tx.Exec(`DELETE FROM automation_quiet WHERE reason='history'`)
		return err
	}
	return nil
}
