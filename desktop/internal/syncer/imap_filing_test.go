package syncer

import (
	"database/sql"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

type fileFirstDelivery struct{ target string }

func (r fileFirstDelivery) BeforeMessageInsert(_ *sql.Tx, _, _ string, _ *mailproto.ParsedEmail, _ string, source IngestSource) PreIngestDecision {
	if source == IngestSourceIncremental {
		return PreIngestDecision{OverrideFolder: r.target}
	}
	return PreIngestDecision{}
}

func (fileFirstDelivery) AfterMessageCommit(*sql.DB, string, string, string, IngestFolders, *mailproto.ParsedEmail, bool, bool, IngestSource, bool) {
}

func TestCloudFolderFirstDelivery(t *testing.T) {
	db := unreadFixture(t, 0)
	cli := folderServer(t, true)
	f, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
	if err != nil {
		t.Fatal(err)
	}
	move := func(from, to string, uids ...imap.UID) {
		t.Helper()
		if _, err := cli.Select(from, nil).Wait(); err != nil {
			t.Fatal(err)
		}
		if _, err := cli.Move(buildCompactUIDSet(uids), to).Wait(); err != nil {
			t.Fatal(err)
		}
	}
	sync := func(want int) {
		t.Helper()
		ids, err := syncSingleMailbox(cli, db, nil, fileFirstDelivery{f.ID}, nil, accounts.EmailAccountDTO{ID: "a"}, mailproto.DiscoveredMailbox{RemoteName: "INBOX", LocalFolder: "inbox"})
		if err != nil || len(ids) != want {
			t.Fatal(ids, err)
		}
	}
	move("INBOX", f.Path, 1, 2)
	sync(0)
	move(f.Path, "INBOX", 1)
	sync(1)
	sync(0)
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE folder LIKE 'imap:%'`, 1)
	checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue WHERE op_type='move'`, 1)
}

func TestCloudFolderMoveFailureRestoresMessages(t *testing.T) {
	db := unreadFixture(t, 0)
	cli := folderServer(t, true)
	f, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
	if err != nil {
		t.Fatal(err)
	}
	ids, err := syncSingleMailbox(cli, db, nil, nil, nil, accounts.EmailAccountDTO{ID: "a"}, mailproto.DiscoveredMailbox{RemoteName: "INBOX", LocalFolder: "inbox"})
	if err != nil || len(ids) != 2 {
		t.Fatal(ids, err)
	}
	if _, err = MoveFolderLocalAndQueue(db, ids, f.ID); err != nil {
		t.Fatal(err)
	}
	if err = cli.Delete(f.Path).Wait(); err != nil {
		t.Fatal(err)
	}
	bus, deltas := recordMailDeltas()
	for range 2 {
		flushIMAPOps(t.Context(), db, cli, "a", bus)
		checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE folder LIKE 'imap:%'`, 2)
	}
	if len(*deltas) != 0 {
		t.Fatal("重试阶段不应刷新")
	}
	flushIMAPOps(t.Context(), db, cli, "a", bus)
	checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue`, 0)
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE folder='inbox'`, 2)
	if len(*deltas) != 1 || len((*deltas)[0].UpdatedIDs) != 2 || (*deltas)[0].FolderCounts["inbox"] != 2 {
		t.Fatal(*deltas)
	}
}

func TestCloudFolderRenameMovesSubtree(t *testing.T) {
	db := unreadFixture(t, 1)
	boxes := []mailproto.DiscoveredMailbox{
		{RemoteName: "Old", LocalFolder: "custom", Delimiter: "/"},
		{RemoteName: "Old/West", LocalFolder: "custom", Delimiter: "/"},
	}
	if err := mailfolders.Reconcile(t.Context(), db, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	parent, err := mailfolders.Lookup(db, "a", boxes[0].LocalFolder)
	if err != nil {
		t.Fatal(err)
	}
	mustHistoryExec(t, db, `UPDATE messages SET folder=?,remote_mailbox_id='a:Old/West' WHERE id='1'`, boxes[1].LocalFolder)
	if _, err = MarkReadLocalAndQueue(db, []string{"1"}, true); err != nil {
		t.Fatal(err)
	}
	if err = mailfolders.RenameLocal(db, parent, "New", map[string]bool{"New": true, "New/West": true}); err != nil {
		t.Fatal(err)
	}
	child, err := mailfolders.Lookup(db, "a", boxes[1].LocalFolder)
	if err != nil || child.Path != "New/West" {
		t.Fatal(child, err)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE remote_mailbox_id='a:New/West'`, 1)
	checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue WHERE remote_mailbox='New/West'`, 1)
}
