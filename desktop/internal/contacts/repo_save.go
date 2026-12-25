package contacts

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/contactval"
)

// 在写入事务中逐字段比较。旧资料只允许原样保留，新增和改写字段都执行当前校验。
func prepareContact(tx *sql.Tx, in *ContactItemDTO) error {
	in.ID = strings.TrimSpace(in.ID)
	email, valid := contactval.NormalizeEmail(in.Email)
	if in.ID == "" && valid {
		err := tx.QueryRow(`SELECT id FROM contacts WHERE LOWER(email) = ?`, email).Scan(&in.ID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	var old ContactItemDTO
	if in.ID != "" {
		err := tx.QueryRow(`SELECT name,email,company,title,phone,note FROM contacts WHERE id=?`, in.ID).
			Scan(&old.Name, &old.Email, &old.Company, &old.Title, &old.Phone, &old.Note)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	if in.Email != old.Email || old.Email == "" {
		if !valid {
			return apperr.New(apperr.CodeInvalidInput, "请输入有效的联系人邮箱地址")
		}
		in.Email = email
	}
	if in.Name != old.Name || old.Email == "" {
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" {
			in.Name, _, _ = strings.Cut(in.Email, "@")
		}
	}
	if in.Note != old.Note {
		in.Note = strings.ReplaceAll(strings.ReplaceAll(in.Note, "\r\n", "\n"), "\r", "\n")
	}
	validText := func(value, previous string, limit int, multiline bool) bool {
		if value == previous {
			return contactval.ValidStoredText(value)
		}
		return contactval.ValidNewText(value, limit, multiline)
	}
	if !contactval.ValidStoredAddress(in.Email) ||
		!validText(in.Name, old.Name, contactval.MaxNameRunes, false) ||
		!validText(in.Company, old.Company, contactval.MaxCompanyRunes, false) ||
		!validText(in.Title, old.Title, contactval.MaxTitleRunes, false) ||
		!validText(in.Phone, old.Phone, contactval.MaxPhoneRunes, false) ||
		!validText(in.Note, old.Note, contactval.MaxNoteRunes, true) {
		return apperr.New(apperr.CodeInvalidInput, "联系人字段包含无效字符或超出长度限制")
	}
	return nil
}

func SaveContact(db *sql.DB, in ContactItemDTO) (ContactItemDTO, error) {
	tx, err := db.Begin()
	if err != nil {
		return ContactItemDTO{}, err
	}
	defer tx.Rollback()
	if err := prepareContact(tx, &in); err != nil {
		return ContactItemDTO{}, err
	}
	if in.ID == "" {
		b := make([]byte, 5)
		_, _ = rand.Read(b)
		in.ID = fmt.Sprintf("cnt-%d-%s", time.Now().UnixMilli(), hex.EncodeToString(b))
	}
	groups, err := canonicalGroupList(tx, in.Groups)
	if err != nil {
		return ContactItemDTO{}, err
	}
	in.Groups = groups
	grpJ, _ := json.Marshal(in.Groups)
	vipInt, blkInt := 0, 0
	if in.VIP {
		vipInt = 1
	}
	if in.Blocked {
		blkInt = 1
	}
	nowMs := time.Now().UnixMilli()
	res, err := tx.Exec(`
		INSERT INTO contacts (
			id, name, email, company, title, phone, note, source_account_id,
			groups_json, is_vip, is_blocked, user_edited, mail_count, last_contact_at, updated_at
		) SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM contact_aliases WHERE email=?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, email=excluded.email, company=excluded.company, title=excluded.title,
			phone=excluded.phone, note=excluded.note, groups_json=excluded.groups_json,
			is_vip=excluded.is_vip, is_blocked=excluded.is_blocked, user_edited=1, updated_at=excluded.updated_at
	`, in.ID, in.Name, in.Email, in.Company, in.Title, in.Phone, in.Note, in.SourceAccountID,
		string(grpJ), vipInt, blkInt, in.MailCount, nowMs, nowMs, strings.ToLower(in.Email))
	if err != nil {
		return ContactItemDTO{}, err
	}
	if count, err := res.RowsAffected(); err != nil {
		return ContactItemDTO{}, err
	} else if count == 0 {
		return ContactItemDTO{}, apperr.New(apperr.CodeInvalidInput, "此邮箱已是联系人的备用邮箱")
	}
	if err := tx.Commit(); err != nil {
		return ContactItemDTO{}, err
	}
	list, _ := ListContacts(db, ContactQuery{Keyword: in.Email})
	for _, c := range list {
		if c.ID == in.ID {
			return c, nil
		}
	}
	in.AvatarText, in.AvatarTone = deriveAvatar(in.Name, in.Email)
	return in, nil
}
