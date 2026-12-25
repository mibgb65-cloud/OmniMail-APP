package search

import (
	"context"
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/contactval"
)

type SenderIdentity struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type SenderGroupSummary struct {
	Count  int `json:"count"`
	Unread int `json:"unread"`
}

func (s SenderIdentity) normalized() (SenderIdentity, error) {
	email, ok := contactval.NormalizeEmail(s.Email)
	name := strings.TrimSpace(s.Name)
	if !ok || !contactval.ValidNewText(name, contactval.MaxNameRunes, false) {
		return SenderIdentity{}, apperr.New(apperr.CodeInvalidInput, "请检查发件人名称和邮箱地址")
	}
	return SenderIdentity{Name: name, Email: email}, nil
}

func ListSenderGroups(ctx context.Context, db *sql.DB) ([]SenderIdentity, error) {
	rows, err := db.QueryContext(ctx, "SELECT name,email FROM sender_groups ORDER BY rowid DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	senders := []SenderIdentity{}
	for rows.Next() {
		var s SenderIdentity
		if err := rows.Scan(&s.Name, &s.Email); err != nil {
			return nil, err
		}
		senders = append(senders, s)
	}
	return senders, rows.Err()
}

func SetSenderGroup(ctx context.Context, db *sql.DB, sender SenderIdentity, enabled bool) error {
	s, err := sender.normalized()
	if err != nil {
		return err
	}
	statement := "DELETE FROM sender_groups WHERE email=? AND name=?"
	if enabled {
		statement = "INSERT INTO sender_groups(email,name) VALUES(?,?) ON CONFLICT(email,name) DO NOTHING"
	}
	_, err = db.ExecContext(ctx, statement, s.Email, s.Name)
	return err
}

// 在游标之前对命中规则的邮件排名。仅对组内邮件计算窗口，其他邮件仍按列表索引翻页。
func senderGroupJoin(where string) string {
	return ` LEFT JOIN (
  SELECT m.id, row_number() OVER ranked AS position,
   count(*) OVER entire AS size, sum(m.is_unread) OVER entire AS unread
  FROM sender_groups s CROSS JOIN messages m
  ON lower(trim(m.sender_email))=s.email AND trim(m.sender_name)=s.name` + where + `
  WINDOW ranked AS (PARTITION BY s.email,s.name ORDER BY m.received_at DESC,m.id DESC),
   entire AS (ranked ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING)
 ) g ON g.id=m.id`
}
