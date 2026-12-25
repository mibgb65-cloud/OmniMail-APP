package enterprise

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type Directory struct {
	Members   []Member `json:"members"`
	Revision  int64    `json:"revision"`
	UpdatedAt int64    `json:"updatedAt"`
}

// 同一读事务保证版本、更新时间与成员来自同一份目录。
func Load(ctx context.Context, db *sql.DB, id string) (Directory, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Directory{}, err
	}
	defer tx.Rollback()
	d := Directory{Members: []Member{}}
	err = tx.QueryRowContext(ctx, `SELECT revision,updated_at FROM enterprise_directory WHERE account_id=?`, id).
		Scan(&d.Revision, &d.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return d, nil
	}
	if err != nil {
		return Directory{}, err
	}
	d.Members, err = readMembers(ctx, tx, id, "")
	return d, err
}

func Replace(ctx context.Context, db *sql.DB, mailbox Mailbox, data Snapshot) error {
	if len(data.Members) == 0 || data.Skipped != 0 || data.Duplicates != 0 {
		return ErrFormat
	}
	if len(data.Members) > MaxMembers {
		return ErrLimit
	}
	entries := collector{seen: make(map[string]bool)}
	for _, m := range data.Members {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := entries.add(m); err != nil {
			return err
		}
	}
	if entries.Skipped != 0 || entries.Duplicates != 0 {
		return ErrFormat
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 只允许原邮箱和同步开始时的版本写入，防止切换账户或迟到的响应覆盖新目录。
	_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO enterprise_directory(account_id,revision,updated_at)
 SELECT id,0,0 FROM accounts WHERE id=? AND `+eligibleMailbox, mailbox.ID)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE enterprise_directory SET revision=revision+1,updated_at=?
 WHERE account_id=? AND revision=? AND EXISTS (SELECT 1 FROM accounts WHERE id=account_id
 AND lower(trim(email))=? AND created_at=? AND `+eligibleMailbox+`)`,
		time.Now().UnixMilli(), mailbox.ID, mailbox.Revision, mailbox.Email, mailbox.CreatedAt)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil {
		return err
	} else if count != 1 {
		return ErrChanged
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM enterprise_members WHERE account_id=?`, mailbox.ID); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO enterprise_members(account_id,email,name,department,title,mobile,phone,fax,pinyin,aliases)
 VALUES(?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, m := range entries.Members {
		if _, err = stmt.ExecContext(ctx, mailbox.ID, m.Email, m.Name, m.Department, m.Title, m.Mobile, m.Phone, m.Fax, m.Pinyin, strings.Join(m.Aliases, " ")); err != nil {
			return err
		}
	}
	return tx.Commit()
}
