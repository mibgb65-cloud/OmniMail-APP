package mailfolders

import (
	"context"
	"database/sql"
	"time"
)

type Preference struct {
	AccountID string `json:"accountId"`
	Incoming  bool   `json:"incoming"`
	Outgoing  bool   `json:"outgoing"`
	Count     int    `json:"count"`
}

const destinations = ` FROM remote_mailboxes m JOIN imap_folders f ON f.mailbox_id=m.id
 WHERE m.local_folder LIKE 'imap:%' AND f.present=1 AND f.selectable=1 AND m.account_id=`

func Preferences(ctx context.Context, db *sql.DB) ([]Preference, error) {
	rows, err := db.QueryContext(ctx, `SELECT a.id,coalesce(s.incoming,0),coalesce(s.outgoing,0),
 (SELECT count(*)`+destinations+`a.id) FROM accounts a LEFT JOIN smart_filing s ON s.account_id=a.id
 WHERE a.protocol='imap' ORDER BY a.created_at,a.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	prefs := []Preference{}
	for rows.Next() {
		var pref Preference
		if err := rows.Scan(&pref.AccountID, &pref.Incoming, &pref.Outgoing, &pref.Count); err != nil {
			return nil, err
		}
		prefs = append(prefs, pref)
	}
	return prefs, rows.Err()
}

func Configure(ctx context.Context, db *sql.DB, account string, incoming, outgoing bool) error {
	res, err := db.ExecContext(ctx, `INSERT INTO smart_filing(account_id,incoming,outgoing,outgoing_since)
 SELECT id,?,?,? FROM accounts a WHERE id=? AND protocol='imap'
 AND (? OR EXISTS(SELECT 1`+destinations+`a.id))
 ON CONFLICT(account_id) DO UPDATE SET incoming=excluded.incoming,outgoing=excluded.outgoing,
 outgoing_since=CASE WHEN smart_filing.outgoing=1 AND excluded.outgoing=1 THEN smart_filing.outgoing_since ELSE excluded.outgoing_since END`,
		incoming, outgoing, time.Now().UnixMilli(), account, !incoming && !outgoing)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return invalid("请先在这个邮箱中创建邮箱文件夹")
	}
	return nil
}

type folderReader interface {
	Query(string, ...any) (*sql.Rows, error)
}

func filingTargets(q folderReader, account string) ([]Folder, error) {
	rows, err := q.Query(`SELECT m.local_folder,m.remote_name,f.delimiter`+destinations+`?`, account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Folder
	for rows.Next() {
		f := Folder{AccountID: account, Present: true, Selectable: true}
		if err = rows.Scan(&f.ID, &f.Path, &f.Delimiter); err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

// 归类只对当前账户启用的方向生效。账户目录暂不可用时正常收信。
func Destination(tx *sql.Tx, account, folder, subject, text, html string, received int64) string {
	var enabled bool
	if err := tx.QueryRow(`SELECT CASE WHEN ?='sent' THEN outgoing=1 AND ?>=outgoing_since ELSE incoming=1 END FROM smart_filing WHERE account_id=?`, folder, received, account).Scan(&enabled); err != nil || !enabled {
		return ""
	}
	folders, err := filingTargets(tx, account)
	if err != nil {
		return ""
	}
	choice, _ := Match(folders, subject, text, html)
	return choice.ID
}

type Example struct {
	Subject string `json:"subject"`
	Folder  string `json:"folder"`
	Path    string `json:"path"`
	Reason  string `json:"reason"`
}

func Preview(ctx context.Context, db *sql.DB, account string) ([]Example, error) {
	folders, err := filingTargets(db, account)
	if err != nil {
		return nil, err
	}
	out := []Example{}
	for _, folder := range []string{"inbox", "sent"} {
		rows, err := db.QueryContext(ctx, `SELECT subject,substr(body_text,1,16384),substr(body_html_sanitized,1,32768)
 FROM messages WHERE account_id=? AND folder=? AND remote_uid>0 ORDER BY received_at DESC, id DESC LIMIT 20`, account, folder)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var subject, text, html string
			if err = rows.Scan(&subject, &text, &html); err != nil {
				rows.Close()
				return nil, err
			}
			match, reason := Match(folders, subject, text, html)
			if match.ID != "" {
				out = append(out, Example{Subject: subject, Folder: folder, Path: match.Path, Reason: reason})
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
