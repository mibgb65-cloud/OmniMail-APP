package contacts

import (
	"slices"
	"strings"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/contactval"
	"omnimail/internal/storage"
)

func TestEditContactWithUnchangedLegacyFields(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	note := strings.Repeat("旧", contactval.MaxNoteRunes+1) + "\r\n"
	_, err = db.Exec(`INSERT INTO contacts(id,name,email,company,note,updated_at)
 VALUES ('legacy','原名','legacy@example.test',?,?,1)`, "旧\x00公司", note)
	if err != nil {
		t.Fatal(err)
	}
	list, err := Directory(db)
	if err != nil || len(list) != 1 {
		t.Fatalf("读取旧联系人失败，err=%v", err)
	}
	item := list[0]
	item.Name, item.VIP, item.Groups = "新名", true, []string{"Sales"}
	if _, err = SaveContact(db, item); err != nil {
		t.Fatal(err)
	}
	bad := item
	bad.Name = "其他姓名"
	bad.Note += "新输入"
	if _, err = SaveContact(db, bad); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("修改后的超长备注应拒绝", err)
	}
	bad = item
	bad.Email = "bad@.."
	if _, err = SaveContact(db, bad); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("修改后的异常邮箱应拒绝", err)
	}
	bad = item
	bad.ID, bad.Email = "copy", "copy@example.test"
	if _, err = SaveContact(db, bad); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("其他联系人不能复用异常字段", err)
	}
	if err := storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	list, err = Directory(db)
	if err != nil || len(list) != 1 {
		t.Fatalf("重开后联系人数量错误，err=%v", err)
	}
	got := list[0]
	if !got.VIP || got.Name != item.Name || got.Company != item.Company || got.Note != note || !slices.Equal(got.Groups, item.Groups) {
		t.Fatal("应保留旧字段并保存姓名、VIP 和分组")
	}
}

func TestVCardIgnoresEmptyAddressSlot(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	if err := EditGroup(db, "create", "", "Sales", nil); err != nil {
		t.Fatal(err)
	}
	raw := "BEGIN:VCARD\nFN:工作\nEMAIL;TYPE=HOME:\nEMAIL;TYPE=WORK:Team@example.test\nEND:VCARD\n" +
		"BEGIN:VCARD\nFN:无地址\nEMAIL:\nEND:VCARD\n" +
		"BEGIN:VCARD\nFN:非法地址\nEMAIL:bad@..\nEMAIL:second@example.test\nEND:VCARD\n"
	result, err := ImportVCardIntoGroup(db, "", raw, "sales")
	if err != nil || result.Imported != 1 || result.Skipped != 2 {
		t.Fatalf("导入结果错误，%+v，err=%v", result, err)
	}
	list, err := Directory(db)
	if err != nil || len(list) != 1 || list[0].Email != "team@example.test" || !slices.Equal(list[0].Groups, []string{"Sales"}) {
		t.Fatal("应按第一个非空且有效的邮箱导入指定分组", err)
	}
}

func TestContactLegacyAddressMustBelongToSameRow(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	_, err = db.Exec(`INSERT INTO contacts(id,name,email,updated_at) VALUES ('c','旧名','old-address',1)`)
	if err != nil {
		t.Fatal(err)
	}
	item := ContactItemDTO{ID: "c", Email: "old-address", Name: "新名", VIP: true}
	saved, err := SaveContact(db, item)
	if err != nil || saved.Email != item.Email || !saved.VIP || saved.Name != item.Name {
		t.Fatalf("应保留旧地址并保存其他字段，错误 %v", err)
	}
	item.ID = "other"
	if _, err := SaveContact(db, item); apperr.CodeOf(err) != apperr.CodeInvalidInput {
		t.Fatal("新记录不能沿用其他记录的异常地址", err)
	}
	item.ID, item.Email = "c", "Updated@Example.test"
	if saved, err = SaveContact(db, item); err != nil || saved.Email != "updated@example.test" {
		t.Fatalf("修正后的地址应规范化，错误 %v", err)
	}
}

func TestNewInputRejectsControlCharacters(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	for _, item := range []ContactItemDTO{
		{Name: "Nul", Email: "nul@example.test", Note: "one\x00two"},
		{Name: "Bad\x01Name", Email: "badname@example.test"},
		{Name: "Bad", Email: "badcompany@example.test", Company: "Acme\x00Corp"},
		{Name: "Bad", Email: "badtitle@example.test", Title: "Role\tTitle"},
		{Name: "Bad", Email: "badphone@example.test", Phone: "123\n456"},
		{Name: "Long", Email: "long@example.test", Note: strings.Repeat("n", contactval.MaxNoteRunes+1)},
	} {
		if _, err := SaveContact(db, item); apperr.CodeOf(err) != apperr.CodeInvalidInput {
			t.Fatalf("新输入应拒绝控制字符或超长字段：%+v err=%v", item, err)
		}
	}
	saved, err := SaveContact(db, ContactItemDTO{
		Name: "正常联系人", Email: "ok@example.test", Note: "第一行\r\n第二行",
	})
	if err != nil || saved.Note != "第一行\n第二行" {
		t.Fatalf("合法备注换行未保留：%+v %v", saved, err)
	}
	card := "BEGIN:VCARD\nFN:Nul Note\nEMAIL:nulcard@example.test\nNOTE:one\x00two\nEND:VCARD\n"
	res, err := ImportVCardContent(db, "", card)
	if err != nil || res.Imported != 0 || res.Skipped != 1 {
		t.Fatalf("含 NUL 的 vCard 应跳过：%+v %v", res, err)
	}
	rows, err := Directory(db)
	if err != nil || len(rows) != 1 || rows[0].Email != "ok@example.test" {
		t.Fatalf("异常输入写入了联系人：%+v %v", rows, err)
	}
}
