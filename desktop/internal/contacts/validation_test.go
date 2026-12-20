package contacts

import (
	"strings"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/contactval"
	"omnimail/internal/storage"
)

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
