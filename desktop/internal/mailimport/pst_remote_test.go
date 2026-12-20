package mailimport

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

func TestPSTSampleToIMAP(t *testing.T) {
	samples := os.Getenv("OMNIMAIL_PST_SAMPLES")
	if samples == "" {
		t.Skip("未提供 go-pst 样例目录")
	}
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	vault, err := security.OpenVault("pst-sample", dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = vault.Set(accounts.VaultImapPassKey("a"), "fixture"); err != nil {
		t.Fatal(err)
	}
	mem := imapmemserver.New()
	user := imapmemserver.NewUser("test@example.test", "fixture")
	if err = user.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	mem.AddUser(user)
	srv := imapserver.New(&imapserver.Options{Caps: imap.CapSet{imap.CapIMAP4rev1: {}}, InsecureAuth: true, NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
		return mem.NewSession(), nil, nil
	}})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()
	if _, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','Test','T','test@example.test','imap','IMAP','imap','127.0.0.1',?,'NONE','localhost',25,'NONE',1)`, ln.Addr().(*net.TCPAddr).Port); err != nil {
		t.Fatal(err)
	}
	sess := &profilemgr.Session{DB: db, Blobs: storage.NewBlobStore(dir), Vault: vault, Ctx: t.Context()}
	deps := RunDeps{DB: db, Blobs: sess.Blobs, UploadPST: func(ctx context.Context, acc, job string, report func(syncer.PSTProgress)) error {
		return syncer.UploadPST(ctx, sess, nil, acc, job, report)
	}}
	eml := filepath.Join(dir, "private.eml")
	if err = os.WriteFile(eml, makeTestEML("<local@example.test>", "sender@example.test", "test@example.test", "Local only", "", "Body"), 0600); err != nil {
		t.Fatal(err)
	}
	req := ImportRequest{AccountID: "a", Paths: []string{filepath.Join(samples, "support.pst"), eml}, SkipDuplicates: true}
	local := RunImport(t.Context(), "offline", req, deps)
	if local.ImportedCount != 18 || local.PSTFolders != 19 {
		t.Fatal("本地导入数错误", local.ImportedCount)
	}
	req.UploadPST = true
	for _, job := range []string{"upload", "retry"} {
		result := RunImport(t.Context(), job, req, deps)
		t.Logf("%s folders=%d uploaded=%d skipped=%d failures=%d", job, result.CloudFolders, result.UploadedCount, result.SkippedDuplicate, result.UploadFailed)
		if result.Status != StatusCompleted || result.UploadFailed != 0 || result.CloudFolders != 19 || result.SkippedDuplicate != 18 || job == "upload" && result.UploadedCount != 17 || job == "retry" && result.UploadedCount != 0 {
			t.Fatal(result.ErrorMessage)
		}
	}
	folders, err := mailfolders.List(db)
	if err != nil || len(folders) != 19 {
		t.Fatal("目录重复", err, len(folders))
	}
	var localOnly int
	if err = db.QueryRow(`SELECT COUNT(*) FROM messages WHERE remote_uid=0 AND folder='archive' AND rfc_message_id='local@example.test'`).Scan(&localOnly); err != nil || localOnly != 1 {
		t.Fatal("EML 误传", err)
	}
}
