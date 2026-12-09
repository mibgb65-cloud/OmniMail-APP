package storage

import "testing"

func TestMailImportMigrationCreatesRawSHAIndex(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("OpenProfileDB: %v", err)
	}
	defer CheckpointAndClose(db)

	if !hasMigrationVersion(db, mailImportMigrationVersion) {
		t.Fatalf("expected migration version %d applied", mailImportMigrationVersion)
	}
	var name string
	err = db.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name='idx_msg_acc_raw_sha'`).Scan(&name)
	if err != nil || name != "idx_msg_acc_raw_sha" {
		t.Fatalf("expected idx_msg_acc_raw_sha index to exist, got name=%q err=%v", name, err)
	}
}
