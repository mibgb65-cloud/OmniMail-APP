package contacts

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"omnimail/internal/storage"
)

func TestLegacyLongGroupPreservedAcrossUpgradeSaveEditAndReopen(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DROP TRIGGER IF EXISTS automation_todo_state;
 ALTER TABLE calendar_events DROP COLUMN completed_at;
 DROP TABLE contact_groups;
 DELETE FROM schema_migrations WHERE version IN (24,25,37,40);`); err != nil {
		t.Fatal(err)
	}
	legacy := strings.Repeat("a", 81)
	data, _ := json.Marshal([]string{"Team", legacy, "team"})
	if _, err := db.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at) VALUES ('1','Legacy','legacy@example.test',?,1)`, string(data)); err != nil {
		t.Fatal(err)
	}
	if err := storage.RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	check := func(label string) {
		t.Helper()
		var raw string
		if err := db.QueryRow(`SELECT groups_json FROM contacts WHERE id='1'`).Scan(&raw); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		var groups []string
		if err := json.Unmarshal([]byte(raw), &groups); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(groups, []string{"Team", legacy}) {
			t.Fatalf("%s: 旧长分组丢失或未去重：%v", label, groups)
		}
		names, err := ListGroupNames(db)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(names, legacy) || !slices.Contains(names, "Team") {
			t.Fatalf("%s: 分组目录缺少旧长分组：%v", label, names)
		}
	}
	check("migration")
	// 编辑无关分组不得丢失长分组成员关系。
	if err := EditGroup(db, "create", "", "Other", nil); err != nil {
		t.Fatal(err)
	}
	check("unrelated edit")
	if err := EditGroup(db, "rename", "Other", "Renamed", nil); err != nil {
		t.Fatal(err)
	}
	check("unrelated rename")
	if err := EditGroup(db, "delete", "Renamed", "", nil); err != nil {
		t.Fatal(err)
	}
	check("unrelated delete")
	// 保存联系人保留已存在的长分组，但新增超长分组仍被拒绝。
	saved, err := SaveContact(db, ContactItemDTO{ID: "1", Name: "Legacy", Email: "legacy@example.test", Groups: []string{"Team", legacy}})
	if err != nil || !slices.Equal(saved.Groups, []string{"Team", legacy}) {
		t.Fatalf("保存联系人丢失长分组：%+v %v", saved, err)
	}
	if _, err := SaveContact(db, ContactItemDTO{Name: "New", Email: "new@example.test", Groups: []string{strings.Repeat("b", 81)}}); err == nil {
		t.Fatal("新增超长分组应被拒绝")
	}
	if err := EditGroup(db, "create", "", strings.Repeat("c", 81), nil); err == nil {
		t.Fatal("新建超长分组应被拒绝")
	}
	longCard := "BEGIN:VCARD\nFN:Long Group\nEMAIL:longgroup@example.test\nCATEGORIES:" + strings.Repeat("d", 81) + "\nEND:VCARD\n"
	if res, err := ImportVCardContent(db, "", longCard); err != nil || res.Imported != 1 {
		t.Fatalf("导入卡片失败：%+v %v", res, err)
	}
	var raw string
	_ = db.QueryRow(`SELECT groups_json FROM contacts WHERE email='longgroup@example.test'`).Scan(&raw)
	if strings.Contains(raw, strings.Repeat("d", 81)) {
		t.Fatalf("vCard 新输入超长分组未被限制：%s", raw)
	}
	// vCard 更新已有联系人时也必须保留旧长分组。
	update := "BEGIN:VCARD\nFN:Legacy\nEMAIL:legacy@example.test\nNOTE:updated\nEND:VCARD\n"
	if res, err := ImportVCardContent(db, "", update); err != nil || res.Updated != 1 {
		t.Fatalf("更新联系人失败：%+v %v", res, err)
	}
	check("vcard update")
	if err := storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	check("reopen")
}
