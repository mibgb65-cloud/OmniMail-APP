package backup

import (
	"slices"
	"testing"
)

func TestRestoredAliasesUseCompleteLowercaseAddress(t *testing.T) {
	db := database(t)
	p := person{Email: "primary@example.test", Aliases: []string{"Work@Example.test"}}
	conflict := snapshot{Version: 1, People: []person{p, {Email: "work@example.test"}}}
	if conflict.check() == nil {
		t.Fatal("同一地址不能同时归属两个联系人")
	}
	_, err := merge(t.Context(), db, snapshot{Version: 1, People: []person{p}})
	checkSync(t, err)
	check := func(want string) {
		t.Helper()
		var alias string
		checkSync(t, db.QueryRow(`SELECT email FROM contact_aliases`).Scan(&alias))
		if alias != want {
			t.Fatalf("备用邮箱未按完整地址规范化，得到 %q", alias)
		}
	}
	check("work@example.test")
	p.Aliases = []string{"Next@Example.test"}
	tx, err := db.Begin()
	checkSync(t, err)
	defer tx.Rollback()
	checkSync(t, writeChanges(tx, change{Edits: []edit{{After: p}}}))
	checkSync(t, tx.Commit())
	check("next@example.test")
}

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
