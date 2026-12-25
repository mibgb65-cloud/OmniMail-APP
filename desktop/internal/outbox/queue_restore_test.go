package outbox

import (
	"testing"

	"omnimail/internal/apperr"
)

func TestUndoRestoreFailureCanRetry(t *testing.T) {
	sess := openTestOutboxSession(t)
	var account string
	if err := sess.DB.QueryRow("SELECT id FROM accounts LIMIT 1").Scan(&account); err != nil {
		t.Fatal(err)
	}
	draft, err := SaveDraft(sess.DB, ComposeDraftState{AccountID: account, To: []string{"review@example.test"}, Subject: "撤销故障测试", Body: "保留正文"})
	if err != nil {
		t.Fatal(err)
	}
	scheduler := NewScheduler(nil, nil)
	job, err := scheduler.SendDraft(sess, SendDraftRequest{DraftID: draft.ID, MinUndoSeconds: 10})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = sess.DB.Exec(`CREATE TRIGGER reject_preview BEFORE INSERT ON messages WHEN NEW.folder='drafts' BEGIN SELECT RAISE(ABORT,'test'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err = scheduler.UndoSend(sess, job.ID); apperr.CodeOf(err) != apperr.CodeDraftRestoreFailed {
		t.Fatal(err)
	}
	if err = DeleteDraft(sess.DB, draft.ID); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("允许删除待恢复的草稿: %v", err)
	}
	modified := draft
	modified.Body = "并发修改"
	if _, err = SaveDraft(sess.DB, modified); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("允许修改待恢复的草稿: %v", err)
	}
	var state string
	var count int
	if err = sess.DB.QueryRow(`SELECT state,(SELECT count(*) FROM messages WHERE folder IN ('drafts','outbox')) FROM outbox_jobs WHERE id=?`, job.ID).Scan(&state, &count); err != nil || state != "canceled" || count != 0 {
		t.Fatal(state, count, err)
	}
	if _, err = sess.DB.Exec("DROP TRIGGER reject_preview"); err != nil {
		t.Fatal(err)
	}
	restored, err := scheduler.UndoSend(sess, job.ID)
	if err != nil || restored.Body != draft.Body {
		t.Fatal(err, restored.Body)
	}
	if err = sess.DB.QueryRow(`SELECT count(*) FROM messages WHERE folder='drafts' AND id=?`, DraftMessageID(draft.ID)).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if _, err = scheduler.UndoSend(sess, job.ID); apperr.CodeOf(err) != apperr.CodeUndoWindowExpired {
		t.Fatal(err)
	}
}
