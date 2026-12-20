package contacts

import (
	"omnimail/internal/storage"
	"slices"
	"testing"
)

func TestGroupMembershipAndVCard(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { storage.CheckpointAndClose(db) }()
	edit := func(op, from, to string, ids ...string) {
		t.Helper()
		if err := EditGroup(db, op, from, to, ids); err != nil {
			t.Fatal(err)
		}
	}
	edit("create", "", "Team, North")
	edit("create", "", "Empty")
	if err := EditGroup(db, "create", "", "empty", nil); err == nil {
		t.Fatal("duplicate name")
	}
	card := "BEGIN:VCARD\nFN:Test\nEMAIL:person@example.test\nCATEGORIES:Original\nNOTE:keep\nEND:VCARD\n"
	if res, err := ImportVCardContent(db, "", card); err != nil || res.Imported != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	for i := 0; i < 2; i++ {
		res, err := ImportVCardIntoGroup(db, "", card, "Team, North")
		if err != nil || res.Updated != 1-i || res.Skipped != i {
			t.Fatalf("%+v %v", res, err)
		}
	}
	check := func(names ...string) string {
		t.Helper()
		rows, err := Directory(db)
		if err != nil || len(rows) != 1 || !slices.Equal(rows[0].Groups, names) || rows[0].Note != "keep" {
			t.Fatalf("membership %v %v", rows, err)
		}
		return rows[0].ID
	}
	id := check("Original", "Team, North")
	if err := EditGroup(db, "move", "Original", "Empty", []string{id, "missing"}); err == nil {
		t.Fatal("missing member")
	}
	check("Original", "Team, North")
	edit("rename", "Original", "Sales")
	edit("move", "Sales", "Empty", id, id)
	check("Team, North", "Empty")
	edit("delete", "Team, North", "")
	check("Empty")
	edit("remove", "Empty", "", id)
	check()
	edit("add", "", "Sales", id)
	check("Sales")
	if err := storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	names, err := ListGroupNames(db)
	if err != nil || slices.Contains(names, "Team, North") || !slices.Contains(names, "Empty") {
		t.Fatalf("groups %v %v", names, err)
	}
	check("Sales")
}
