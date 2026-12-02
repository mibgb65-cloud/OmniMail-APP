package storage

import "testing"

func TestFullSyncJobsMigrationAndCascade(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenProfileDB(dir)
	if err != nil {
		t.Fatalf("open profile db: %v", err)
	}
	defer CheckpointAndClose(db)

	_, err = db.Exec(`INSERT INTO accounts(
		id,name,short_tag,email,provider,provider_label,auth_mode,
		imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at
	) VALUES (
		'acc-1','Work','工作','me@omnimail.dev','imap','IMAP','imap',
		'imap.omnimail.dev',993,'SSL/TLS','smtp.omnimail.dev',465,'SSL/TLS',1000
	)`)
	if err != nil {
		t.Fatalf("insert account: %v", err)
	}

	_, err = db.Exec(`INSERT INTO full_sync_jobs(
		account_id,state,include_junk,current_folder,fetched_count,last_error,started_at,updated_at,completed_at
	) VALUES ('acc-1','running',1,'inbox',42,'',1000,1050,0)`)
	if err != nil {
		t.Fatalf("insert full_sync_jobs: %v", err)
	}

	// 验证重复执行迁移幂等且不丢失已有记录
	if err := migrateFullSyncJobs(db); err != nil {
		t.Fatalf("idempotent migrateFullSyncJobs: %v", err)
	}

	var state, folder string
	var includeJunk, fetched int
	if err := db.QueryRow(`SELECT state, include_junk, current_folder, fetched_count
		FROM full_sync_jobs WHERE account_id = 'acc-1'`).Scan(&state, &includeJunk, &folder, &fetched); err != nil {
		t.Fatalf("query full_sync_jobs: %v", err)
	}
	if state != "running" || includeJunk != 1 || folder != "inbox" || fetched != 42 {
		t.Fatalf("unexpected row: state=%s junk=%d folder=%s fetched=%d", state, includeJunk, folder, fetched)
	}

	// 验证删除账号时外键级联清理任务记录
	if _, err := db.Exec(`DELETE FROM accounts WHERE id = 'acc-1'`); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	var count int
	_ = db.QueryRow(`SELECT COUNT(1) FROM full_sync_jobs WHERE account_id = 'acc-1'`).Scan(&count)
	if count != 0 {
		t.Fatalf("expected cascade delete on full_sync_jobs, got count=%d", count)
	}
}
