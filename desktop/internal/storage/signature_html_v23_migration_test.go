package storage

import "testing"

func TestMigrateAccountSignatureHTMLIdempotent(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatalf("OpenProfileDB failed: %v", err)
	}
	defer db.Close()

	var colCount int
	if err := db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info('accounts') WHERE name = 'signature_html'`).Scan(&colCount); err != nil {
		t.Fatalf("query pragma_table_info failed: %v", err)
	}
	if colCount != 1 {
		t.Fatalf("expected accounts.signature_html column, got count=%d", colCount)
	}
	if !hasMigrationVersion(db, signatureHTMLMigrationVersion) {
		t.Fatalf("expected migration version %d to be recorded", signatureHTMLMigrationVersion)
	}

	if err := migrateAccountSignatureHTML(db); err != nil {
		t.Fatalf("second migrateAccountSignatureHTML call should be idempotent: %v", err)
	}
}
