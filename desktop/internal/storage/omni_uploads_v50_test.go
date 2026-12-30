package storage

import "testing"

func TestOmniUploadsMigration(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	if !hasMigrationVersion(db, omniUploadsVersion) {
		t.Fatal("缺少上传元数据迁移")
	}
	if _, err := db.Exec(`INSERT INTO omni_uploads(id,name,size,mime,sha256,created_at) VALUES ('u','note.txt',1,'text/plain','abc',1)`); err != nil {
		t.Fatal(err)
	}
}
