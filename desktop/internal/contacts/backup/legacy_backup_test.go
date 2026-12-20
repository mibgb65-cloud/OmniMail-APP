package backup

import (
	"strings"
	"testing"

	"omnimail/internal/storage"
)

func TestLegacyAbnormalDataBackupRestoreRoundTrip(t *testing.T) {
	db := database(t)
	long := seedLegacyContacts(t, db)
	pw := "legacy-test-passphrase"
	data, summary, err := Export(t.Context(), db, pw)
	if err != nil || summary.Contacts != 2 {
		t.Fatalf("异常历史数据导致备份失败：%+v %v", summary, err)
	}
	target := database(t)
	result, err := Restore(t.Context(), target, pw, data)
	if err != nil || result.Added != 2 {
		t.Fatalf("恢复失败：%+v %v", result, err)
	}
	restored, err := readSnapshot(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	checkLegacySnapshot(t, restored, long)
	// 再次恢复保持幂等，不重复添加联系人或分组。
	again, err := Restore(t.Context(), target, pw, data)
	if err != nil || again.Added != 0 {
		t.Fatalf("重复恢复错误：%+v %v", again, err)
	}
	rows, err := target.Query(`SELECT count(*) FROM contacts`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatal("缺少联系人计数")
	}
	var count int
	if err := rows.Scan(&count); err != nil || count != 2 {
		t.Fatalf("重复恢复产生重复联系人：%d %v", count, err)
	}
	_ = storage.CheckpointAndClose(target)
}

func TestRestoreMergesLegacyGroupsAndPreservesLocalContent(t *testing.T) {
	target := database(t)
	long := strings.Repeat("l", 81)
	if _, err := target.Exec(`INSERT INTO contact_groups(name) VALUES ('Team'),(?),('Empty')`, long); err != nil {
		t.Fatal(err)
	}
	if _, err := target.Exec(`INSERT INTO contacts(id,name,email,note,groups_json,updated_at)
		VALUES ('local','本机名','local@example.test','保留备注',?,1)`, `["Team","`+long+`"]`); err != nil {
		t.Fatal(err)
	}
	src := snapshot{Version: 1, Groups: []string{"team", "Design", long, "Empty"}, People: []person{
		{Email: "local@example.test", Name: "云端名", Groups: []string{"team", "Design"}},
		{Email: "new@example.test", Name: "新成员", Groups: []string{"team", long}, Aliases: []string{"new-alias@example.test"}},
	}}
	result, err := merge(t.Context(), target, src)
	if err != nil || result.Added != 1 {
		t.Fatalf("恢复合并失败：%+v %v", result, err)
	}
	s, err := readSnapshot(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.People) != 2 {
		t.Fatalf("合并后联系人数量错误：%d", len(s.People))
	}
	teamCount := 0
	for _, name := range s.Groups {
		if strings.EqualFold(name, "team") {
			teamCount++
		}
	}
	if teamCount != 1 {
		t.Fatalf("恢复后大小写分组重复：%v", s.Groups)
	}
	for _, p := range s.People {
		if p.Email == "local@example.test" {
			if p.Note != "保留备注" || p.Name != "云端名" ||
				!containsString(p.Groups, "Team") || !containsString(p.Groups, long) || !containsString(p.Groups, "Design") {
				t.Fatalf("本机资料或旧长分组成员丢失：%+v", p)
			}
		} else if p.Email == "new@example.test" {
			if len(p.Groups) != 2 || !containsString(p.Groups, "Team") || !containsString(p.Groups, long) ||
				!containsString(p.Aliases, "new-alias@example.test") {
				t.Fatalf("新成员分组或备用邮箱错误：%+v", p)
			}
		}
	}
}
