package storage

import (
	"database/sql"
	"fmt"
	"strings"
)

// 只在候选邮件或关联资料变动后重算数量，空闲时跳过大邮箱的全量扫描。
func installThresholdChanges(tx *sql.Tx) error {
	for _, table := range []string{"messages", "message_labels", "attachments", "automation_rule_hits", "automation_filed", "contacts", "contact_aliases", "answered_messages", "reply_reminders", "message_chat_digest"} {
		var ok bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)`, table).Scan(&ok)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
			query := fmt.Sprintf(`CREATE TRIGGER IF NOT EXISTS automation_threshold_%s_%s AFTER %s ON %s
    WHEN EXISTS (SELECT 1 FROM automation_specs WHERE event='threshold' AND dirty=0)
    BEGIN UPDATE automation_specs SET dirty=1 WHERE event='threshold' AND dirty=0; END;`, table, strings.ToLower(op), op, table)
			if _, err = tx.Exec(query); err != nil {
				return err
			}
		}
	}
	return nil
}
