package contacts

import (
	"fmt"
	"strings"
	"testing"

	"omnimail/internal/storage"
)

func TestExportVCardExportsBeyondListLimitAndSelectedIDs(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	const total = 505
	for i := 0; i < total; i++ {
		id := fmt.Sprintf("c-%03d", i)
		name := fmt.Sprintf("Person %03d", i)
		email := fmt.Sprintf("person%03d@example.test", i)
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at) VALUES (?,?,?,'[]',?)`, id, name, email, i); err != nil {
			t.Fatal(err)
		}
	}
	all, err := ExportVCardContent(db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(all, "BEGIN:VCARD"); got != total {
		t.Fatalf("导出应包含全部 %d 位联系人，实际 %d", total, got)
	}
	selected, err := ExportVCardContent(db, []string{"c-504", "c-000"})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(selected, "BEGIN:VCARD"); got != 2 {
		t.Fatalf("指定 ID 导出数量错误：%d", got)
	}
	if !strings.Contains(selected, "person504@example.test") || strings.Contains(selected, "person001@example.test") {
		t.Fatalf("指定 ID 导出内容错误：%s", selected)
	}
	// 列表分页边界保持不变。
	page, err := ListContacts(db, ContactQuery{})
	if err != nil || len(page) != 500 {
		t.Fatalf("列表分页应保持 500 条：%d %v", len(page), err)
	}
}
