package syncer

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

func folderServer(t *testing.T, move bool) *imapclient.Client {
	t.Helper()
	caps := imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapUIDPlus: {}}
	if move {
		caps[imap.CapMove] = struct{}{}
	}
	return folderServerWithCaps(t, caps)
}

func folderServerWithCaps(t *testing.T, caps imap.CapSet) *imapclient.Client {
	t.Helper()
	mem := imapmemserver.New()
	user := imapmemserver.NewUser("qq", "pass")
	if err := user.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"one", "two"} {
		raw := "From: send@example.test\r\nMessage-ID: <" + id + "@example.test>\r\nSubject: Test\r\n\r\nSample"
		if _, err := user.Append("INBOX", strings.NewReader(raw), &imap.AppendOptions{Time: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	mem.AddUser(user)
	server := imapserver.New(&imapserver.Options{Caps: caps, InsecureAuth: true, NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
		if !caps.Has(imap.CapUIDPlus) {
			return legacyCopySession{mem.NewSession()}, nil, nil
		}
		return mem.NewSession(), nil, nil
	}})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve(ln) }()
	t.Cleanup(func() { _ = server.Close(); _ = ln.Close() })
	return dialHistoryFixture(t, func() (*imapclient.Client, error) { return dialFixtureIMAP(ln.Addr().String()) })
}

func TestCloudFolderRoundTrip(t *testing.T) {
	for _, move := range []bool{true, false} {
		name := "MOVE"
		if !move {
			name = "UIDPLUS"
		}
		t.Run(name, func(t *testing.T) {
			db := unreadFixture(t, 0)
			cli := folderServer(t, move)
			acc := accounts.EmailAccountDTO{ID: "a", Email: "test@example.test"}
			root, err := createIMAPFolder(t.Context(), db, cli, "a", "", "客户")
			if err != nil {
				t.Fatal(err)
			}
			child, err := createIMAPFolder(t.Context(), db, cli, "a", root.ID, "欧洲")
			if err != nil || child.Path != "客户/欧洲" || !child.Selectable {
				t.Fatal(child, err)
			}
			if _, err = createIMAPFolder(t.Context(), db, cli, "a", root.ID, "欧洲"); err == nil {
				t.Fatal("同名目录")
			}
			ids, err := syncSingleMailbox(cli, db, nil, nil, nil, acc, mailproto.DiscoveredMailbox{RemoteName: "INBOX", LocalFolder: "inbox"})
			if err != nil || len(ids) != 2 {
				t.Fatal(ids, err)
			}
			if _, err = MoveFolderLocalAndQueue(db, ids, child.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = MarkReadLocalAndQueue(db, ids, true); err != nil {
				t.Fatal(err)
			}
			FlushOpQueue(db, cli, "a")
			checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE remote_mailbox_id='a:客户/欧洲' AND remote_uid>0`, 2)
			FlushOpQueue(db, cli, "a")
			checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue`, 0)
			if sel, err := cli.Select("INBOX", nil).Wait(); err != nil || sel.NumMessages != 0 {
				t.Fatal(sel, err)
			}
			added, err := syncSingleMailbox(cli, db, nil, nil, nil, acc, mailproto.DiscoveredMailbox{RemoteName: child.Path, LocalFolder: child.ID})
			if err != nil || len(added) != 0 {
				t.Fatal("重复入库", added, err)
			}
			if data, err := cli.UIDSearch(&imap.SearchCriteria{Flag: []imap.Flag{imap.FlagSeen}}, nil).Wait(); err != nil || len(data.AllUIDs()) != 2 {
				t.Fatal(data, err)
			}
			checkCount(t, db, `SELECT COUNT(*) FROM messages`, 2)
		})
	}
}

func TestCloudFolderIsolation(t *testing.T) {
	db := unreadFixture(t, 2)
	t0 := time.Now()
	for _, account := range []string{"a", "b"} {
		boxes := []mailproto.DiscoveredMailbox{{RemoteName: "work", Delimiter: ".", LocalFolder: "custom"}}
		if err := mailfolders.Reconcile(t.Context(), db, account, boxes, t0); err != nil {
			t.Fatal(err)
		}
		path, err := mailfolders.CreatePath(db, []mailproto.DiscoveredMailbox{{RemoteName: "work", Delimiter: ".", LocalFolder: "custom"}}, account, boxes[0].LocalFolder, "invoices")
		if err != nil || path != "work.invoices" {
			t.Fatal(path, err)
		}
	}
	for _, target := range []string{"custom", "invalid", mailfolders.ID("b", "work")} {
		if _, err := MoveFolderLocalAndQueue(db, []string{"1", "2"}, target); err == nil {
			t.Fatal("错误目标被接受")
		}
	}
	if err := mailfolders.Reconcile(t.Context(), db, "a", nil, t0.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveFolderLocalAndQueue(db, []string{"1"}, mailfolders.ID("a", "work")); err == nil {
		t.Fatal("允许失效目标")
	}
	checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder='inbox'", 2)
	checkCount(t, db, "SELECT COUNT(*) FROM imap_op_queue", 0)
}
