package backup

import (
	"slices"
	"testing"
)

func TestSyncAliasesAndDeletion(t *testing.T) {
	ctx := t.Context()
	a, b := openDevice(t, t.TempDir()), openDevice(t, t.TempDir())
	main, alt := "main@example.test", "alt@example.test"
	_, err := merge(ctx, a, snapshot{Version: 1, People: []person{{Email: main, Aliases: []string{alt}, Name: "Cloud"}}})
	checkSync(t, err)
	_, err = merge(ctx, b, snapshot{Version: 1, People: []person{{Email: alt, Aliases: []string{main}, Name: "Second", Note: "from second"}}})
	checkSync(t, err)
	initial := exchangeRound(t, a)
	extra := exchangeRound(t, b, initial)
	if len(extra) == 0 {
		t.Fatal("本机备注丢失")
	}
	exchangeRound(t, a, initial, extra)
	exchangeRound(t, b, extra)
	s, err := readSnapshot(ctx, b)
	checkSync(t, err)
	if len(s.People) != 1 || s.People[0].Email != main || !slices.Equal(s.People[0].Aliases, []string{alt}) || s.People[0].Note != "from second" || s.People[0].Name != "Cloud" {
		t.Fatal("主地址与备用地址交叉时合并错误")
	}
	_, err = a.Exec("DELETE FROM contacts")
	checkSync(t, err)
	removed := exchangeRound(t, a)
	exchangeRound(t, b, removed)
	_, err = b.Exec(`INSERT INTO contacts(id,name,email,user_edited,updated_at) VALUES('old','From mail',?,0,1)`, main)
	checkSync(t, err)
	if len(exchangeRound(t, b)) != 0 {
		t.Fatal("从历史邮件提取的旧联系人被重新上传")
	}
	_, err = merge(ctx, b, snapshot{Version: 1, People: []person{{Email: main, Name: "New"}}})
	checkSync(t, err)
	if len(exchangeRound(t, b)) == 0 {
		t.Fatal("手动重新添加后未上传")
	}
}
