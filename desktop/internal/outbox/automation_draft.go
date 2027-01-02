package outbox

import (
	"database/sql"
	"errors"
)

// 同一回合重试同一份内容时复用草稿。不同收件人、不同来源和用户后续编辑各自独立。
func SaveAutomationDraft(db *sql.DB, d ComposeDraftState, turn string) (ComposeDraftState, error) {
	var prior ComposeDraftState
	repeated := errors.New("复用本回合已保存的草稿")
	saved, err := saveWithUpdate(db, d, func(tx *sql.Tx, draft ComposeDraftState) error {
		if err := markAutomationDraft(tx, draft); err != nil {
			return err
		}
		var run int64
		if err := tx.QueryRow(`SELECT id FROM agent_automation_runs WHERE turn_id=? AND turn_id<>'' AND status='running'`, turn).Scan(&run); err != nil {
			return err
		}
		rows, err := tx.Query(`SELECT d.id FROM automation_receipts c JOIN drafts d ON d.id=c.draft
   WHERE c.run_id=? AND c.approval='' AND d.account_id=? AND d.mode=? AND d.reply_to_mail_id=? AND d.subject=?`, run, draft.AccountID, draft.Mode, draft.ReplyToMailID, draft.Subject)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err = rows.Scan(&id); err != nil {
				return err
			}
			prior, err = GetDraft(tx, id)
			if err != nil {
				return err
			}
			candidate := draft
			candidate.ID, candidate.UpdatedAtUnixMs = prior.ID, prior.UpdatedAtUnixMs
			if DraftVersion(candidate) == DraftVersion(prior) {
				return repeated
			}
		}
		if err = rows.Err(); err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO automation_receipts(run_id,draft,approval) VALUES(?,?,'')`, run, draft.ID)
		return err
	})
	if err == repeated {
		return prior, nil
	}
	return saved, err
}
