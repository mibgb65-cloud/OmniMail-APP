package mailimport

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailfolders"
	"omnimail/internal/syncer"
)

func TestImportTargetChanged(t *testing.T) {
	sess, user := imapImportSession(t)
	mgr := NewManager(nil)
	local := runAutomatic(t, sess, mgr, popFixture(t))
	review := func() syncer.ImportSyncPlan {
		plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", local.JobID, "")
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	if err := user.Create("项目", nil); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []syncer.ImportSyncTarget{{}, {FolderID: "项目"}, {FolderID: mailfolders.ID("b", "项目")}, {Create: true, Name: "  "}, {Create: true, Name: "a/b"}, {Create: true, Name: "INBOX"}, {Create: true, Name: strings.Repeat("例", 101)}} {
		plan := review()
		if _, err := mgr.StartSyncTo(sess, nil, plan.ID, bad); err == nil {
			t.Fatal("接受了无效目标", bad)
		}
	}
	plan := review()
	id := syncFolderID(t, plan, "项目")
	if err := user.Delete("项目"); err != nil {
		t.Fatal(err)
	}
	done := selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{FolderID: id})
	if done.Status != StatusFailed || done.UploadedCount != 0 {
		t.Fatal(done)
	}
	assertServerCount(t, user, "项目", -1)
	plan = review()
	if err := user.Create("项目", nil); err != nil {
		t.Fatal(err)
	}
	done = selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{Create: true, Name: "项目"})
	if done.Status != StatusFailed || done.UploadedCount != 0 {
		t.Fatal(done)
	}
	assertServerCount(t, user, "项目", 0)
	assertServerCount(t, user, "INBOX", 0)
	if p := review(); p.Total != 5 {
		t.Fatal(p)
	}
}

func TestImportTargetInterrupted(t *testing.T) {
	for _, receive := range []bool{true, false} {
		sess, user := imapImportSession(t)
		mgr := NewManager(nil)
		root := t.TempDir()
		raw := string(makeTestEML("<pending@example.test>", "from@example.test", "test@example.test", "subject", "Fri, 21 May 2021 12:00:00 +0800", "Content"))
		putClientFile(t, root, "test@example.test/来源/one.eml", raw)
		job := runAutomatic(t, sess, mgr, root)
		info, err := user.Append("INBOX", strings.NewReader(raw), &imap.AppendOptions{Time: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = sess.DB.Exec(`UPDATE pst_messages SET pending_box='a:INBOX'`); err != nil {
			t.Fatal(err)
		}
		if receive {
			if _, err = sess.DB.Exec(`INSERT INTO remote_mailboxes(id,account_id,local_folder,remote_name,uid_validity,updated_at) VALUES('a:INBOX','a','inbox','INBOX',?,1)`, info.UIDValidity); err != nil {
				t.Fatal(err)
			}
			_, created, err := syncer.IngestMessage(sess.DB, sess.Blobs, nil, syncer.IngestInput{AccountID: "a", RemoteMailboxID: "a:INBOX", Folder: "inbox", RemoteUID: uint32(info.UID), RawBytes: []byte(raw)})
			if err != nil || created {
				t.Fatal("断线后普通收信没有认领原记录", err)
			}
		} else {
			plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", job.JobID, "")
			if err != nil || plan.SuggestedID != syncFolderID(t, plan, "INBOX") {
				t.Fatal(plan, err)
			}
			done := selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{Create: true, Name: "另一个目标"})
			if done.Status != StatusFailed {
				t.Fatal(done)
			}
			assertServerCount(t, user, "另一个目标", -1)
			plan, err = mgr.PreviewSync(t.Context(), sess, nil, "a", job.JobID, "")
			if err != nil {
				t.Fatal(err)
			}
			done = selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{FolderID: plan.SuggestedID})
			if done.AlreadyRemote != 1 || done.UploadedCount != 0 || done.UploadFailed != 0 {
				t.Fatal(done)
			}
		}
		assertServerCount(t, user, "INBOX", 1)
		var count int
		if err = sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id WHERE m.remote_uid=? AND m.folder='inbox' AND p.folder_id='inbox' AND p.pending_box=''`, info.UID).Scan(&count); err != nil || count != 1 {
			t.Fatal(count, err)
		}
	}
}
