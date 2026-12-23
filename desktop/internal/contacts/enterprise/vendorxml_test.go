package enterprise

import (
	"testing"

	"golang.org/x/text/encoding/unicode"
)

const vendorXMLSample = `<?xml version="1.0" encoding="gb18030" ?>
<address>
    <info type="version" value="5" />
    <info type="addressbegin" id="root@example.test" name="企业地址簿" list="list@example.test" parent="0" />
    <info type="closed" id="46" name="公司" parent="0" rank="1">
        <info type="closed" id="24" name="领导层" parent="46" rank="1">
            <info type="child" id="ONE@example.test" name="王明" tel="101" mobile="102" bpcall="" fax="103" parent="24" job="主管" employeeid="" displayEmail="one@example.test" />
        </info>
        <info type="closed" id="5" name="研发部" parent="46" rank="1">
            <info type="child" id="one@example.test" name="王明" tel="" mobile="" bpcall="" fax="" parent="5" job="" employeeid="" displayEmail="one@example.test" />
            <info type="child" id="lin@example.test" name="林禾" tel="" mobile="" bpcall="" fax="" parent="5" job="" employeeid="" displayEmail="lin@example.test" />
        </info>
    </info>
    <info type="groupbegin" id=" " name="我的通讯录" list="g@example.test" parent="0" />
    <info type="groupclosed" id="-1" name="未分组通讯录" parent="0" rank="1">
        <info type="child" id="friend@example.test" name="朋友" parent="-1" />
    </info>
    <info type="maillistbegin" id=" " name="邮件组列表" list=" " parent="0" />
</address>`

func parseVendorSample(raw string) (Snapshot, error) {
	value, err := decode([]byte(raw))
	if err != nil {
		return Snapshot{}, err
	}
	c := collector{seen: map[string]bool{}}
	err = c.vendorXML(value)
	return c.Snapshot, err
}

func TestVendorDirectoryXML(t *testing.T) {
	result, err := parseVendorSample(vendorXMLSample)
	if err != nil || len(result.Members) != 2 || result.Duplicates != 0 || result.Skipped != 0 {
		t.Fatal("厂商目录解析失败", err)
	}
	one, lin := result.Members[0], result.Members[1]
	if one.Email != "one@example.test" || one.Name != "王明" || one.Title != "主管" || one.Phone != "101" || one.Mobile != "102" || one.Fax != "103" {
		t.Fatal("成员字段映射错误", one)
	}
	if one.Department != "公司 / 领导层 · 公司 / 研发部" || one.Pinyin != "wangming wm" {
		t.Fatal("多部门合并或拼音错误", one.Department, one.Pinyin)
	}
	if lin.Email != "lin@example.test" || lin.Department != "公司 / 研发部" || lin.Pinyin != "linhe lh" {
		t.Fatal("成员解析错误", lin)
	}
	wide, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder().String(vendorXMLSample)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := parseVendorSample(wide); err != nil || len(out.Members) != 2 {
		t.Fatal("UTF-16 目录解析失败", err)
	}
}

func TestVendorDirectoryRejectsBrokenInput(t *testing.T) {
	head := `<address><info type="closed" id="1" name="公司" parent="0">`
	for _, value := range []string{
		head + `<info type="child" id="bad" name="坏地址" parent="1" /></info></address>`,
		head + `</info><info type="closed" id="" name="空部门" parent="0" /></address>`,
		head + `</info></address><address></address>`,
		`<address><info type="version" value="5" /></address>`,
		`<address><info type="closed" id="1" name="公司" parent="0">`,
		`<address><info type="closed" id="1" name="公司" parent="0" note="x"><!-- c --></info></address><extra/>`,
	} {
		if _, err := parseVendorSample(value); err == nil {
			t.Fatal("接受了无效的厂商目录", value)
		}
	}
	cycle := `<address><info type="closed" id="1" name="甲" parent="2" /><info type="closed" id="2" name="乙" parent="1" />
<info type="child" id="man@example.test" name="成员" parent="1" /></address>`
	out, err := parseVendorSample(cycle)
	if err != nil || len(out.Members) != 1 || out.Members[0].Department != "乙 / 甲" {
		t.Fatal("部门循环处理异常", err)
	}
}
