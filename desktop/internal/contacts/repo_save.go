package contacts

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/contactval"
)

func SaveContact(db *sql.DB, in ContactItemDTO) (ContactItemDTO, error) {
	email, ok := contactval.NormalizeEmail(in.Email)
	if !ok {
		return ContactItemDTO{}, apperr.New(apperr.CodeInvalidInput, "请输入有效的联系人邮箱地址")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = email[:strings.IndexByte(email, '@')]
	}
	company, title, phone := in.Company, in.Title, in.Phone
	note := strings.ReplaceAll(strings.ReplaceAll(in.Note, "\r\n", "\n"), "\r", "\n")
	if !contactval.ValidNewText(name, contactval.MaxNameRunes, false) ||
		!contactval.ValidNewText(company, contactval.MaxCompanyRunes, false) ||
		!contactval.ValidNewText(title, contactval.MaxTitleRunes, false) ||
		!contactval.ValidNewText(phone, contactval.MaxPhoneRunes, false) ||
		!contactval.ValidNewText(note, contactval.MaxNoteRunes, true) {
		return ContactItemDTO{}, apperr.New(apperr.CodeInvalidInput, "联系人字段包含无效字符或超出长度限制")
	}
	id := strings.TrimSpace(in.ID)
	if id == "" {
		_ = db.QueryRow(`SELECT id FROM contacts WHERE LOWER(email) = ?`, email).Scan(&id)
	}
	if id == "" {
		b := make([]byte, 5)
		_, _ = rand.Read(b)
		id = fmt.Sprintf("cnt-%d-%s", time.Now().UnixMilli(), hex.EncodeToString(b))
	}
	groups, err := canonicalGroupList(db, in.Groups)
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
	res, err := db.Exec(`
		INSERT INTO contacts (
			id, name, email, company, title, phone, note, source_account_id,
			groups_json, is_vip, is_blocked, user_edited, mail_count, last_contact_at, updated_at
		) SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM contact_aliases WHERE email=?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name, email=excluded.email, company=excluded.company, title=excluded.title,
			phone=excluded.phone, note=excluded.note, groups_json=excluded.groups_json,
			is_vip=excluded.is_vip, is_blocked=excluded.is_blocked, user_edited=1, updated_at=excluded.updated_at
	`, id, name, email, company, title, phone, note, in.SourceAccountID,
		string(grpJ), vipInt, blkInt, in.MailCount, nowMs, nowMs, email)
	if err != nil {
		return ContactItemDTO{}, err
	}
	if count, err := res.RowsAffected(); err != nil {
		return ContactItemDTO{}, err
	} else if count == 0 {
		return ContactItemDTO{}, apperr.New(apperr.CodeInvalidInput, "此邮箱已是联系人的备用邮箱")
	}
	list, _ := ListContacts(db, ContactQuery{Keyword: email})
	for _, c := range list {
		if c.ID == id || strings.EqualFold(c.Email, email) {
			return c, nil
		}
	}
	in.ID = id
	in.Name = name
	in.Email = email
	in.AvatarText, in.AvatarTone = deriveAvatar(name, email)
	return in, nil
}
