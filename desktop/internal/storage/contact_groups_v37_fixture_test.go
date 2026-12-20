package storage

import (
	"database/sql"
	"slices"
	"strings"
	"testing"
)

func seedLegacyGroups(t *testing.T, db *sql.DB) string {
	t.Helper()
	long := strings.Repeat("g", 81)
	for _, name := range []string{"Team", "team", "Design", "design", "Empty", long} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO contact_groups(name) VALUES (?)`, name); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range []struct{ id, email, groups string }{
		{"c1", "one@example.test", `["team","TEAM","` + long + `"]`},
		{"c2", "two@example.test", `["design","Empty"]`},
		{"c3", "three@example.test", `not-json`},
	} {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at) VALUES (?,?,?,?,1)`, row.id, row.id, row.email, row.groups); err != nil {
			t.Fatal(err)
		}
	}
	return long
}

func assertLegacyGroupsNormalized(t *testing.T, db *sql.DB, long string) {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM contact_groups ORDER BY rowid`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	rows.Close()
	for _, want := range []string{"Team", "Design", "Empty", long} {
		if !slices.Contains(names, want) {
			t.Fatalf("缺少分组 %q：%v", want, names)
		}
	}
	team, design := 0, 0
	for _, name := range names {
		if strings.EqualFold(name, "team") {
			team++
		}
		if strings.EqualFold(name, "design") {
			design++
		}
	}
	if team != 1 || design != 1 {
		t.Fatalf("大小写分组未合并：%v", names)
	}
	var raw string
	if err := db.QueryRow(`SELECT groups_json FROM contacts WHERE id='c1'`).Scan(&raw); err != nil || raw != `["Team","`+long+`"]` {
		t.Fatalf("旧长分组或成员关系丢失：%q %v", raw, err)
	}
	if err := db.QueryRow(`SELECT groups_json FROM contacts WHERE id='c2'`).Scan(&raw); err != nil || raw != `["Design","Empty"]` {
		t.Fatalf("空组成员关系错误：%q %v", raw, err)
	}
	if err := db.QueryRow(`SELECT groups_json FROM contacts WHERE id='c3'`).Scan(&raw); err != nil || raw != `not-json` {
		t.Fatalf("异常旧分组字段被改写：%q %v", raw, err)
	}
	assertIntegrity(t, db)
}
