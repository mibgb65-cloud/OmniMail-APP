package syncer

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/mailfolders"
)

func TestJunkMoveReusedMessageID(t *testing.T) {
	db := unreadFixture(t, 2)
	raw := []byte("From: sender@example.test\r\nMessage-ID: <same@example.test>\r\n\r\nsecond")
	digest := sha256.Sum256(raw)
	mustHistoryExec(t, db, `UPDATE messages SET remote_mailbox_id='a:Orders',remote_uid=0,rfc_message_id='same@example.test',
 raw_blob_sha256=CASE id WHEN '2' THEN 'different' ELSE ? END`, hex.EncodeToString(digest[:]))
	in := IngestInput{AccountID: "a", RemoteMailboxID: "a:Orders", RemoteUID: 41, RawBytes: raw, Folder: mailfolders.ID("a", "Orders")}
	id, created, err := IngestMessage(db, nil, nil, in)
	if err != nil || created || id != "1" {
		t.Fatalf("同一 Message-ID 绑定了其他原件 %q %t %v", id, created, err)
	}
	checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE id='2' AND remote_uid=0", 1)
}

func TestJunkPreviouslyMovedCopy(t *testing.T) {
	for _, mode := range []string{"flags", "empty", "uid-present", "other-content", "pending", "other-account", "has-label"} {
		t.Run(mode, func(t *testing.T) {
			db := unreadFixture(t, 2)
			folder := mailfolders.ID("a", "Orders")
			mustHistoryExec(t, db, `INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,updated_at) VALUES
 ('a:Junk','a','Junk','spam',1,0),('a:Orders','a','Orders',?,2,0)`, folder)
			mustHistoryExec(t, db, `UPDATE messages SET rfc_message_id='same@example.test', raw_blob_sha256='same',folder=?,
 remote_mailbox_id=CASE id WHEN '1' THEN 'a:Junk' ELSE 'a:Orders' END`, folder)
			mustHistoryExec(t, db, `INSERT INTO messages_fts(message_id,subject) SELECT id,subject FROM messages`)
			var fetched []*imapclient.FetchMessageBuffer
			switch mode {
			case "uid-present":
				fetched = []*imapclient.FetchMessageBuffer{{UID: 1}}
			case "other-content":
				mustHistoryExec(t, db, "UPDATE messages SET raw_blob_sha256='different' WHERE id='2'")
			case "pending":
				if _, err := ToggleStarLocalAndQueue(db, []string{"1"}, true); err != nil {
					t.Fatal(err)
				}
			case "other-account":
				mustHistoryExec(t, db, "UPDATE messages SET account_id='b' WHERE id='2'")
			case "has-label":
				mustHistoryExec(t, db, "INSERT INTO labels VALUES('kept','Kept','#aaa'); INSERT INTO message_labels VALUES('1','kept')")
			}
			var changes syncMessageChanges
			var err error
			if mode == "empty" {
				err = resetMailboxMessages(t.Context(), db, backfillMailboxRow{ID: "a:Junk", AccountID: "a", UIDValidity: 1}, &changes)
			} else {
				local := map[imap.UID]localFlagState{1: {id: "1", thread: "th", unread: true}}
				err = reconcileFlagChunk(db, "a", "a:Junk", []imap.UID{1}, local, fetched, &changes)
			}
			if err != nil {
				t.Fatal(err)
			}
			want := 2
			if mode == "flags" || mode == "empty" {
				want = 1
			}
			checkCount(t, db, "SELECT COUNT(*) FROM messages", want)
			checkCount(t, db, "SELECT COUNT(*) FROM messages_fts", want)
			checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE id='2' AND remote_uid=2", 1)
			if len(changes.removed) != 2-want {
				t.Fatalf("列表移除数量异常 %d", len(changes.removed))
			}
		})
	}
}
