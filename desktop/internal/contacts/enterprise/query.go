package enterprise

import (
	"context"
	"database/sql"
	"strings"
)

// 地址黑名单同时覆盖个人联系人的备用邮箱。查询不改变收件拦截计数。
const blocked = `m.email IN (
 SELECT lower(email) FROM contacts WHERE is_blocked=1
 UNION ALL SELECT lower(a.email) FROM contact_aliases a JOIN contacts c ON c.id=a.contact_id WHERE c.is_blocked=1
 UNION ALL SELECT target FROM blacklist_entries WHERE kind='address'
 ) OR EXISTS (SELECT 1 FROM blacklist_entries b WHERE b.kind='domain' AND
 (substr(m.email,instr(m.email,'@')+1)=b.target OR substr(m.email,-length(b.target)-1)='.'||b.target))`

type reader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func Suggest(ctx context.Context, db *sql.DB, id, query string) ([]Member, error) {
	q, ok := clean(strings.ToLower(query), 160)
	if !ok || q == "" {
		return []Member{}, nil
	}
	return readMembers(ctx, db, id, q)
}

func readMembers(ctx context.Context, db reader, id, q string) ([]Member, error) {
	statement := `SELECT m.name,m.email,m.department,m.title,m.mobile,m.phone,m.fax,m.pinyin,m.aliases, (` + blocked + `) AS blocked
 FROM enterprise_members m WHERE m.account_id=? `
	args := []any{id}
	if q != "" {
		statement += `AND (instr(lower(m.name),?2) OR instr(m.email,?2) OR instr(lower(m.department),?2)
   OR instr(m.pinyin,?2) OR instr(m.aliases,?2) OR instr(lower(m.title),?2)) AND NOT blocked
   ORDER BY (m.email=?2 OR lower(m.name)=?2) DESC, instr(m.email,?2)=1 DESC, m.name,m.email LIMIT 10`
		args = append(args, q)
	} else {
		statement += `ORDER BY m.department,m.name,m.email`
	}
	rows, err := db.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Member{}
	for rows.Next() {
		var m Member
		var aliases string
		if err := rows.Scan(&m.Name, &m.Email, &m.Department, &m.Title, &m.Mobile, &m.Phone, &m.Fax, &m.Pinyin, &aliases, &m.Blocked); err != nil {
			return nil, err
		}
		m.Aliases = strings.Fields(aliases)
		list = append(list, m)
	}
	return list, rows.Err()
}
