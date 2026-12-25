package contacts

import (
	"slices"
	"strings"
	"testing"

	"omnimail/internal/storage"
)

func TestMixedCaseGroupsUpgradeFilterRenameDeleteAndReopen(t *testing.T) {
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
	for _, row := range []struct{ id, email, groups string }{
		{"c1", "one@example.test", `["Team"]`},
		{"c2", "two@example.test", `["team"]`},
		{"c3", "three@example.test", `["TEAM","Design"]`},
		{"c4", "four@example.test", `["design","核心项目组"]`},
		{"c5", "five@example.test", `["Ärzte"]`},
		{"c6", "six@example.test", `["ärzte"]`},
	} {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at) VALUES (?,?,?,?,1)`, row.id, row.id, row.email, row.groups); err != nil {
			t.Fatal(err)
		}
	}
	if err := storage.RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	names, err := ListGroupNames(db)
	if err != nil {
		t.Fatal(err)
	}
	teamCount, designCount := 0, 0
	for _, name := range names {
		if strings.EqualFold(name, "team") {
			teamCount++
		}
		if strings.EqualFold(name, "design") {
			designCount++
		}
	}
	if teamCount != 1 || designCount != 1 || !slices.Contains(names, "Team") || !slices.Contains(names, "Design") {
		t.Fatalf("升级后分组未合并大小写别名：%v", names)
	}
	all, err := Directory(db)
	if err != nil || len(all) != 6 {
		t.Fatalf("directory: %v %v", all, err)
	}
	for _, c := range all {
		for _, g := range c.Groups {
			if strings.EqualFold(g, "team") && g != "Team" || strings.EqualFold(g, "design") && g != "Design" {
				t.Fatalf("联系人分组未使用规范名：%+v", c)
			}
		}
	}
	filtered, err := ListContacts(db, ContactQuery{Group: "team"})
	if err != nil || len(filtered) != 3 {
		t.Fatalf("按小写分组筛选结果错误：%d %v", len(filtered), err)
	}
	unicodeCount := 0
	for _, name := range names {
		if strings.EqualFold(name, "ärzte") {
			unicodeCount++
		}
	}
	if unicodeCount != 1 {
		t.Fatalf("Unicode 大小写分组未合并：%v", names)
	}
	if err := EditGroup(db, "rename", "ärzte", "Medizin", nil); err != nil {
		t.Fatalf("Unicode 分组重命名失败：%v", err)
	}
	if err := EditGroup(db, "delete", "medizin", "", nil); err != nil {
		t.Fatal(err)
	}
	if err := EditGroup(db, "rename", "team", "Crew", nil); err != nil {
		t.Fatal(err)
	}
	filtered, err = ListContacts(db, ContactQuery{Group: "crew"})
	if err != nil || len(filtered) != 3 {
		t.Fatalf("重命名后成员未全部迁移：%d %v", len(filtered), err)
	}
	names, _ = ListGroupNames(db)
	if slices.Contains(names, "Team") || slices.Contains(names, "team") || !slices.Contains(names, "Crew") {
		t.Fatalf("重命名留下旧分组：%v", names)
	}
	if err := EditGroup(db, "delete", "crew", "", nil); err != nil {
		t.Fatal(err)
	}
	rows, err := Directory(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range rows {
		if containsStr(c.Groups, "Crew") {
			t.Fatalf("删除分组后联系人仍保留成员关系：%+v", c)
		}
	}
	if _, err := db.Exec(`INSERT INTO contact_groups(name) VALUES ('Ghost'),('ghost')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE contacts SET groups_json='["Ghost"]' WHERE id='c1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE contacts SET groups_json='["ghost"]' WHERE id='c2'`); err != nil {
		t.Fatal(err)
	}
	if err := EditGroup(db, "delete", "Ghost", "", nil); err != nil {
		t.Fatal(err)
	}
	names, _ = ListGroupNames(db)
	for _, name := range names {
		if strings.EqualFold(name, "ghost") {
			t.Fatalf("删除后仍有幽灵分组：%v", names)
		}
	}
	if err := storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	names, _ = ListGroupNames(db)
	for _, name := range names {
		if strings.EqualFold(name, "team") || strings.EqualFold(name, "crew") || strings.EqualFold(name, "ghost") {
			t.Fatalf("重开后出现残留分组：%v", names)
		}
	}
	rows, _ = Directory(db)
	for _, c := range rows {
		if containsStr(c.Groups, "Ghost") || containsStr(c.Groups, "Crew") {
			t.Fatalf("重开后联系人仍有已删除分组：%+v", c)
		}
	}
}
