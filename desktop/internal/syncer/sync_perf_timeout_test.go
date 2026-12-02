package syncer

import (
	"context"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

type stalledSelectSession struct {
	imapserver.Session
	conn     *imapserver.Conn
	listHits *atomic.Int32
}

func (s *stalledSelectSession) Select(mailbox string, options *imap.SelectOptions) (*imap.SelectData, error) {
	if strings.EqualFold(mailbox, "HANG") {
		<-time.After(10 * time.Second)
	}
	return s.Session.Select(mailbox, options)
}

func (s *stalledSelectSession) List(w *imapserver.ListWriter, ref string, patterns []string, options *imap.ListOptions) error {
	if s.listHits != nil {
		s.listHits.Add(1)
	}
	return s.Session.List(w, ref, patterns, options)
}

func startStalledIMAPTestServer(t *testing.T, listHits *atomic.Int32) string {
	t.Helper()
	mem := imapmemserver.New()
	user := imapmemserver.NewUser("u@example.com", "pw")
	_ = user.Create("INBOX", nil)
	_ = user.Create("Archive", nil)
	mem.AddUser(user)

	srv := imapserver.New(&imapserver.Options{
		NewSession: func(c *imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return &stalledSelectSession{
				Session:  mem.NewSession(),
				conn:     c,
				listHits: listHits,
			}, nil, nil
		},
		InsecureAuth: true,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close(); _ = ln.Close() })
	go func() { _ = srv.Serve(ln) }()
	return ln.Addr().String()
}

func TestIMAPCommandTimeoutAndIdleInboxOnlyFastPath(t *testing.T) {
	var listHits atomic.Int32
	addr := startStalledIMAPTestServer(t, &listHits)

	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cli := imapclient.New(conn, nil)
	if err := cli.Login("u@example.com", "pw").Wait(); err != nil {
		_ = cli.Close()
		t.Fatal(err)
	}

	// 1. 验证半开假死命令能在超时后主动断开底层 Socket，不再无限卡死
	start := time.Now()
	_, err = runIMAPWithTimeout(context.Background(), cli, 90*time.Millisecond, "SELECT HANG", func() (*imap.SelectData, error) {
		return cli.Select("HANG", nil).Wait()
	})
	if err == nil || !strings.Contains(err.Error(), "超时") {
		t.Fatalf("expected timeout error, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("expected fast socket break on timeout, took %s", elapsed)
	}

	// 2. 验证 IDLE 唤醒且已初始化 INBOX 时仅同步 INBOX，跳过全目录 LIST
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	_, err = db.Exec(`
		INSERT INTO accounts (id,name,short_tag,email,provider,provider_label,auth_mode,status,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES ('acc-1','Test','Test','u@example.com','imap','IMAP','password','syncing','127.0.0.1',993,'NONE','127.0.0.1',25,'NONE',1);
		INSERT INTO remote_mailboxes (id,account_id,remote_name,local_folder,uid_validity,last_uid,updated_at)
		VALUES ('mb-1','acc-1','INBOX','inbox',1,10,1);
	`)
	if err != nil {
		t.Fatal(err)
	}

	conn2, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	cli2 := imapclient.New(conn2, nil)
	defer cli2.Close()
	if err := cli2.Login("u@example.com", "pw").Wait(); err != nil {
		t.Fatal(err)
	}

	w := &SyncWorker{
		accountID: "acc-1",
		sess:      &profilemgr.Session{ProfileDir: dir, DB: db},
	}
	boxes, err := w.resolveCycleMailboxes(context.Background(), cli2, triggerModeInboxOnly)
	if err != nil {
		t.Fatalf("resolveCycleMailboxes: %v", err)
	}
	if len(boxes) != 1 || boxes[0].LocalFolder != "inbox" {
		t.Fatalf("expected inbox-only fast path, got %+v", boxes)
	}
	if listHits.Load() != 0 {
		t.Fatalf("expected zero LIST commands during seeded IDLE fast path, got %d", listHits.Load())
	}
}

func TestSemaphoreCapAndMemoryBoundedFetchBatches(t *testing.T) {
	uids := []imap.UID{1, 2, 3, 4, 5}
	sizes := map[imap.UID]int64{
		1: 8 * 1024 * 1024,
		2: 8 * 1024 * 1024,
		3: 8 * 1024 * 1024,
		4: 8 * 1024 * 1024,
		5: 8 * 1024 * 1024,
	}
	batches := splitUIDsByBatchAndBytes(uids, sizes)
	if len(batches) != 3 || len(batches[0]) != 2 || len(batches[1]) != 2 || len(batches[2]) != 1 {
		t.Fatalf("expected 20MiB cap to split 5x8MiB into [2,2,1], got %+v", batches)
	}

	sem := make(chan struct{}, maxConcurrentAccountSyncs)
	w := &SyncWorker{sem: sem}
	var active, peak atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, ok := w.acquireSyncSlot(context.Background())
			if !ok {
				return
			}
			defer release()
			cur := active.Add(1)
			for {
				old := peak.Load()
				if cur <= old || peak.CompareAndSwap(old, cur) {
					break
				}
			}
			time.Sleep(15 * time.Millisecond)
			active.Add(-1)
		}()
	}
	wg.Wait()
	if peak.Load() > maxConcurrentAccountSyncs {
		t.Fatalf("expected peak concurrent sync workers <= %d, got %d", maxConcurrentAccountSyncs, peak.Load())
	}
}
