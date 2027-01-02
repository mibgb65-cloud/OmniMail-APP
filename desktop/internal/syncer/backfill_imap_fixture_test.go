package syncer

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
)

type historyIMAPBehavior struct {
	profile *profilemgr.Session
	raw     func(int) string
	fetch   func(*imapserver.Conn, *imapserver.FetchWriter, imapserver.Session, imap.NumSet, *imap.FetchOptions) error
	search  func(*imapserver.Conn, *imap.SearchCriteria) error
}

type historyIMAPSession struct {
	imapserver.Session
	conn *imapserver.Conn
	historyIMAPBehavior
}

func (s *historyIMAPSession) Fetch(w *imapserver.FetchWriter, set imap.NumSet, opts *imap.FetchOptions) error {
	if s.fetch != nil {
		return s.fetch(s.conn, w, s.Session, set, opts)
	}
	return s.Session.Fetch(w, set, opts)
}

func (s *historyIMAPSession) Search(kind imapserver.NumKind, criteria *imap.SearchCriteria, opts *imap.SearchOptions) (*imap.SearchData, error) {
	if s.search != nil {
		if err := s.search(s.conn, criteria); err != nil {
			return nil, err
		}
	}
	return s.Session.Search(kind, criteria, opts)
}

func newHistoryIMAP(t *testing.T, size int, behavior historyIMAPBehavior) imapReconnectFunc {
	t.Helper()
	mem := imapmemserver.New()
	user := imapmemserver.NewUser("qq", "pass")
	if err := user.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= size; i++ {
		raw := fmt.Sprintf("From: sender@example.test\r\nTo: qq@example.test\r\nMessage-ID: <history%d@example.test>\r\nSubject: History %d\r\n\r\nBody\r\n", i, i)
		if behavior.raw != nil {
			raw = behavior.raw(i)
		}
		if _, err := user.Append("INBOX", strings.NewReader(raw), &imap.AppendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	mem.AddUser(user)
	srv := imapserver.New(&imapserver.Options{InsecureAuth: true,
		NewSession: func(c *imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return &historyIMAPSession{Session: mem.NewSession(), conn: c, historyIMAPBehavior: behavior}, nil, nil
		}})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close(); _ = ln.Close() })
	if sess := behavior.profile; sess != nil {
		sess.Vault, err = security.OpenVault("imap-fixture", sess.ProfileDir)
		if err != nil {
			t.Fatal(err)
		}
		if err = sess.Vault.Set(accounts.VaultImapPassKey("acc-qq"), "pass"); err != nil {
			t.Fatal(err)
		}
		mustHistoryExec(t, sess.DB, `UPDATE accounts SET username='qq',imap_host='127.0.0.1',imap_port=?,imap_security='none' WHERE id='acc-qq'`, ln.Addr().(*net.TCPAddr).Port)
	}
	go func() { _ = srv.Serve(ln) }()
	return func() (*imapclient.Client, error) { return dialFixtureIMAP(ln.Addr().String()) }
}

func newHistorySession(t *testing.T, oldest, total uint32) (*profilemgr.Session, backfillMailboxRow) {
	t.Helper()
	dir, db := openTestQQDB(t)
	mb := backfillMailboxRow{ID: "acc-qq:INBOX", AccountID: "acc-qq", RemoteName: "INBOX", LocalFolder: "inbox", UIDValidity: 1}
	mustHistoryExec(t, db, `INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,last_uid,oldest_uid,total_count,updated_at)
		VALUES (?,?,?,?,1,99,?,?,1)`, mb.ID, mb.AccountID, mb.RemoteName, mb.LocalFolder, oldest, total)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	sess := &profilemgr.Session{Ctx: ctx, DB: db, ProfileDir: dir}
	return sess, readHistoryMailbox(t, sess, mb.ID)
}

func mustHistoryExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func readHistoryMailbox(t *testing.T, sess *profilemgr.Session, id string) backfillMailboxRow {
	t.Helper()
	mb, err := loadBackfillMailbox(sess.Ctx, sess.DB, id)
	if err != nil {
		t.Fatal(err)
	}
	return mb
}

func dialHistoryFixture(t *testing.T, dial imapReconnectFunc) *imapclient.Client {
	t.Helper()
	cli, err := dial()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeIMAPQuietly(cli, true) })
	return cli
}

func runHistoryFixture(sess *profilemgr.Session, mb backfillMailboxRow, cli *imapclient.Client, dial imapReconnectFunc,
	hooks PipelineHooks, report func(backfillStep)) error {
	acc := accounts.EmailAccountDTO{ID: mb.AccountID, Email: "qq@example.test"}
	next, err := backfillMailboxIMAPWithClient(sess.Ctx, cli, dial, sess, hooks, acc, mb, fullSyncBatchLimit, nil, report)
	closeIMAPQuietly(next, err != nil)
	return err
}

type routeHistoryToArchive struct{}

func (routeHistoryToArchive) BeforeMessageInsert(*sql.Tx, string, string, *mailproto.ParsedEmail, string, IngestSource) PreIngestDecision {
	return PreIngestDecision{OverrideFolder: "archive"}
}

func (routeHistoryToArchive) AfterMessageCommit(*sql.DB, string, string, string, IngestFolders,
	*mailproto.ParsedEmail, bool, bool, IngestSource, bool) {
}
