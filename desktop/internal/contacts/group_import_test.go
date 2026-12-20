package contacts

import (
	"slices"
	"strings"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/storage"
)

func TestGroupCaseDedupAndImportBoundaries(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	if err := EditGroup(db, "create", "", "Team", nil); err != nil {
		t.Fatal(err)
	}
	if err := EditGroup(db, "create", "", "team", nil); err == nil {
		t.Fatal("大小写不同的重名分组应被拒绝")
	}
	card := "BEGIN:VCARD\nFN:Case User\nEMAIL:Case@Example.Test\nCATEGORIES:team,TEAM,Design\nEND:VCARD\n"
	res, err := ImportVCardIntoGroup(db, "", card, "Team")
	if err != nil || res.Imported != 1 {
		t.Fatalf("import: %+v %v", res, err)
	}
	rows, err := Directory(db)
	if err != nil || len(rows) != 1 {
		t.Fatalf("directory: %+v %v", rows, err)
	}
	if rows[0].Email != "case@example.test" || !slices.Equal(rows[0].Groups, []string{"Team", "Design"}) {
		t.Fatalf("分组应按不区分大小写去重：%+v", rows[0])
	}
	names, err := ListGroupNames(db)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, name := range names {
		if strings.EqualFold(name, "team") {
			count++
		}
	}
	if count != 1 || !slices.Contains(names, "Design") {
		t.Fatalf("分组目录大小写重复：%v", names)
	}
	if err := EditGroup(db, "rename", "Design", "DESIGN", nil); err != nil {
		t.Fatalf("case-only rename: %v", err)
	}
	rows, _ = Directory(db)
	if !slices.Equal(rows[0].Groups, []string{"Team", "DESIGN"}) {
		t.Fatalf("重命名后成员未更新：%+v", rows[0].Groups)
	}
	if err := EditGroup(db, "remove", "design", "", []string{rows[0].ID}); err != nil {
		t.Fatalf("大小写不同的小组名应可移除成员：%v", err)
	}
	rows, _ = Directory(db)
	if !slices.Equal(rows[0].Groups, []string{"Team"}) {
		t.Fatalf("移除成员失败：%+v", rows[0].Groups)
	}
	big := "BEGIN:VCARD\nFN:Big\nEMAIL:big@example.test\nEND:VCARD\n" + strings.Repeat("x", MaxVCardImportBytes)
	if _, err := ImportVCardContent(db, "", big); err == nil {
		t.Fatal("超限文件应被拒绝")
	}
	if _, err := ImportVCardContent(db, "", "BEGIN:VCARD\nFN:Bad\nEMAIL:bad@example.test\n"+string([]byte{0xff, 0xfe})); err == nil {
		t.Fatal("非法 UTF-8 应被拒绝")
	}
	invalid := "BEGIN:VCARD\nFN:No End\nEMAIL:noend@example.test\n" +
		"BEGIN:VCARD\nFN:Bad Mail\nEMAIL:not-an-email\nCATEGORIES:Boundary\nEND:VCARD\n" +
		"BEGIN:VCARD\nFN:Good\nEMAIL:good@example.test\nEND:VCARD\n"
	res, err = ImportVCardContent(db, "", invalid)
	if err != nil || res.Imported != 1 || res.Skipped != 1 {
		t.Fatalf("边界记录处理错误：%+v %v", res, err)
	}
	if _, err := ImportVCardIntoGroup(db, "", "BEGIN:VCARD\nFN:X\nEMAIL:x@example.test\nEND:VCARD\n", "Missing"); err == nil {
		t.Fatal("不存在的目标分组应被拒绝")
	}
	rows, _ = Directory(db)
	if len(rows) != 2 {
		t.Fatalf("边界导入写入了多余联系人：%+v", rows)
	}
}

func TestSaveContactValidatesEmailAndCanonicalGroups(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	if err := EditGroup(db, "create", "", "Team", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveContact(db, ContactItemDTO{Name: "Bad", Email: "foo@.."}); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatalf("非法邮箱应被拒绝：%v", err)
	}
	saved, err := SaveContact(db, ContactItemDTO{Name: "Saved", Email: "Saved@Example.Test", Groups: []string{"team"}})
	if err != nil || saved.Email != "saved@example.test" || !slices.Equal(saved.Groups, []string{"Team"}) {
		t.Fatalf("保存联系人未规范邮箱或分组：%+v %v", saved, err)
	}
}
