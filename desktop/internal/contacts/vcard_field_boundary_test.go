package contacts

import (
	"strings"
	"testing"

	"omnimail/internal/storage"
)

func TestVCardImportFieldBoundaries(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	cards := []string{
		"BEGIN:VCARD\nFN:" + strings.Repeat("x", 1<<20) + "\nEMAIL:foo@..\nTEL:123\rNOTE:abc\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:" + strings.Repeat("x", 1<<20) + "\nEMAIL:longfn@example.test\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Mail\nEMAIL:foo@..\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Mail 2\nEMAIL:foo@bar..com\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Mail 3\nEMAIL:foo@-bar.com\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Mail 4\nEMAIL:foo@bar.\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Phone\nEMAIL:badphone@example.test\nTEL:12\t3\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Note\nEMAIL:badnote@example.test\nNOTE:" + strings.Repeat("n", 4001) + "\nEND:VCARD\n",
		"BEGIN:VCARD\nFN:Bad Control\nEMAIL:badctl@example.test\nORG:Acme\x01Corp\nEND:VCARD\n",
	}
	for i, card := range cards {
		res, err := ImportVCardContent(db, "", card)
		if err != nil || res.Imported != 0 || res.Skipped != 1 {
			t.Fatalf("异常卡片 %d 应被跳过：%+v %v", i, res, err)
		}
	}
	many := make([]string, 33)
	for i := range many {
		many[i] = "Group" + strings.Repeat("A", i+1)
	}
	manyCard := "BEGIN:VCARD\nFN:Too Many Groups\nEMAIL:many@example.test\nCATEGORIES:" + strings.Join(many, ",") + "\nEND:VCARD\n"
	if res, err := ImportVCardContent(db, "", manyCard); err != nil || res.Imported != 0 || res.Skipped != 1 {
		t.Fatalf("超过分组上限的卡片应被跳过：%+v %v", res, err)
	}
	rows, _ := Directory(db)
	if len(rows) != 0 {
		t.Fatalf("异常字段写入了联系人：%+v", rows)
	}

	crCard := "BEGIN:VCARD\rFN:CR Phone\rEMAIL:crphone@example.test\rTEL:123\rNOTE:abc\rEND:VCARD\r"
	if res, err := ImportVCardContent(db, "", crCard); err != nil || res.Imported != 1 {
		t.Fatalf("裸回车换行解析失败：%+v %v", res, err)
	}
	rows, _ = Directory(db)
	if len(rows) != 1 || rows[0].Phone != "123" || rows[0].Note != "abc" || strings.ContainsAny(rows[0].Phone, "\r\n") {
		t.Fatalf("电话或备注保留控制字符：%+v", rows)
	}
	noteCard := "BEGIN:VCARD\nFN:Note User\nEMAIL:note@example.test\nNOTE:line1\\nline2\nEND:VCARD\n"
	if res, err := ImportVCardContent(db, "", noteCard); err != nil || res.Imported != 1 {
		t.Fatalf("备注换行导入失败：%+v %v", res, err)
	}
	rows, _ = Directory(db)
	var noteID string
	for _, c := range rows {
		if c.Email == "note@example.test" {
			noteID = c.ID
			if c.Note != "line1\nline2" {
				t.Fatalf("合法备注换行未保留：%q", c.Note)
			}
		}
	}
	exported, err := ExportVCardContent(db, []string{noteID})
	if err != nil || !strings.Contains(exported, `NOTE:line1\nline2`) || strings.Contains(exported, "NOTE:line1\nline2") {
		t.Fatalf("备注换行未安全导出：%q %v", exported, err)
	}
}

func TestVCardPhoneEscapingAndTelURIRoundTrip(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	card := "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Alice\r\nEMAIL:alice@example.test\r\nTEL:123;456\r\nEND:VCARD\r\n"
	if res, err := ImportVCardContent(db, "", card); err != nil || res.Imported != 1 {
		t.Fatalf("初次导入失败：%+v %v", res, err)
	}
	exported, err := ExportVCardContent(db, nil)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(fresh)
	if res, err := ImportVCardContent(fresh, "", exported); err != nil || res.Imported != 1 {
		t.Fatalf("导出再导入失败：%+v %v", res, err)
	}
	rows, _ := Directory(fresh)
	if len(rows) != 1 || rows[0].Phone != "123;456" {
		t.Fatalf("电话转义往返不一致：%+v", rows)
	}

	uriCard := "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Uri\r\nEMAIL:uri@example.test\r\nTEL;VALUE=uri:tel:+1-555-0100;ext=123\r\nEND:VCARD\r\n"
	if res, err := ImportVCardContent(db, "", uriCard); err != nil || res.Imported != 1 {
		t.Fatalf("vCard 4.0 tel URI 导入失败：%+v %v", res, err)
	}
	rows, _ = Directory(db)
	var uriPhone string
	for _, c := range rows {
		if c.Email == "uri@example.test" {
			uriPhone = c.Phone
		}
	}
	if uriPhone != "+1-555-0100 ext 123" {
		t.Fatalf("tel URI 未规范化为可读电话：%q", uriPhone)
	}
}
