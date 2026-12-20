package backup

import (
	"database/sql"
	"strings"
	"testing"
)

// seedLegacyContacts 直接写入旧版本可能留下的异常数据：非法邮箱、超长字段、控制字符、
// 81 字符历史分组与大小写别名。用于验证备份和增量同步不会因此整体失败或静默丢失。
func seedLegacyContacts(t *testing.T, db *sql.DB) string {
	t.Helper()
	long := strings.Repeat("l", 81)
	for _, name := range []string{"Team", "team", long, "Empty"} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO contact_groups(name) VALUES (?)`, name); err != nil {
			t.Fatal(err)
		}
	}
	note := strings.Repeat("n", (1<<20)+5)
	if _, err := db.Exec(`INSERT INTO contacts(id,name,email,phone,note,groups_json,is_vip,updated_at)
		VALUES ('legacy',?,?,?,?,?,1,1)`,
		strings.Repeat("N", 10000), "legacy@@bad", "12\x013", note, `["team","Team","`+long+`"]`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)`, "Legacy-Alias@@Bad", "legacy"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at)
		VALUES ('normal','Normal','normal@example.test','["Unknown"]',1)`); err != nil {
		t.Fatal(err)
	}
	return long
}

func checkLegacySnapshot(t *testing.T, s snapshot, long string) {
	t.Helper()
	if len(s.People) != 2 {
		t.Fatalf("联系人数量错误：%d", len(s.People))
	}
	for _, name := range []string{"Team", "Empty", long, "Unknown"} {
		if !containsString(s.Groups, name) {
			t.Fatalf("缺少分组 %q：%v", name, s.Groups)
		}
	}
	teamCount := 0
	for _, name := range s.Groups {
		if strings.EqualFold(name, "team") {
			teamCount++
		}
	}
	if teamCount != 1 {
		t.Fatalf("大小写分组未合并：%v", s.Groups)
	}
	var legacy, normal *person
	for i := range s.People {
		switch s.People[i].Email {
		case "legacy@@bad":
			legacy = &s.People[i]
		case "normal@example.test":
			normal = &s.People[i]
		}
	}
	if legacy == nil || normal == nil {
		t.Fatalf("旧异常联系人或正常联系人丢失：%+v", s.People)
	}
	if len(legacy.Name) != 10000 || legacy.Phone != "12\x013" || len(legacy.Note) != (1<<20)+5 || !legacy.VIP {
		t.Fatalf("旧异常联系人内容被改写：%+v", legacy)
	}
	if !containsString(legacy.Groups, "Team") || !containsString(legacy.Groups, long) || len(legacy.Groups) != 2 {
		t.Fatalf("旧长分组成员关系错误：%v", legacy.Groups)
	}
	if !containsString(legacy.Aliases, "legacy-alias@@bad") {
		t.Fatalf("备用邮箱丢失：%v", legacy.Aliases)
	}
	if !containsString(normal.Groups, "Unknown") {
		t.Fatalf("未知历史分组丢失：%v", normal.Groups)
	}
}

func containsString(list []string, target string) bool {
	for _, value := range list {
		if value == target {
			return true
		}
	}
	return false
}
