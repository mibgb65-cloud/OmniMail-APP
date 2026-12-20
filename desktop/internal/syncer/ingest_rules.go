package syncer

import (
	"database/sql"
	"omnimail/internal/mailfolders"
)

func applyIngestRules(tx *sql.Tx, in IngestInput, id string, d PreIngestDecision, now int64) error {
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
