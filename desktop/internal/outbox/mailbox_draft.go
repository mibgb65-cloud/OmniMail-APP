package outbox

import (
	"database/sql"
	"encoding/json"
	"regexp"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
)

var draftCIDAttribute = regexp.MustCompile(`\s+data-omnimail-cid="[^"]*"`)

// 邮件箱里的原稿可能已绑定 IMAP UID。编辑副本使用独立的草稿和图片记录，
// 原稿仍可继续同步或移动，清理原稿也不会让正在编辑的图片失效。
func copyMailboxDraft(db *sql.DB, id string) (ComposeDraftState, error) {
	var account, subject, body, html, to, cc, bcc, sha string
	err := db.QueryRow(`SELECT account_id,subject,body_text,body_html_sanitized,to_json,cc_json,bcc_json,raw_blob_sha256
 FROM messages WHERE id=? AND folder='drafts' AND id NOT LIKE 'draftmsg-%'`, id).Scan(&account, &subject, &body, &html, &to, &cc, &bcc, &sha)
	if err == sql.ErrNoRows {
		return ComposeDraftState{}, apperr.New(apperr.CodeNotFound, "这封草稿已移出草稿箱")
	}
	if err != nil {
		return ComposeDraftState{}, err
	}
	// 使用原有正文和签名，保持收件人、抄送和密送各自的位置。
	req := CreateDraftRequest{AccountID: account, Subject: subject, Body: body}
	for _, group := range []struct {
		raw    string
		target *[]string
	}{{to, &req.PrefillTo}, {cc, &req.PrefillCc}, {bcc, &req.PrefillBcc}} {
		var list []mailproto.EmailAddress
		if group.raw != "" && json.Unmarshal([]byte(group.raw), &list) != nil {
			return ComposeDraftState{}, apperr.New(apperr.CodeInvalidInput, "无法读取草稿中的收件人")
		}
		*group.target = mailproto.FormatReplyTargetList(list)
	}
	draft, err := PrepareDraft(db, config.AppSettings{}, req)
	if err != nil {
		return ComposeDraftState{}, err
	}
	draft.Attachments = copyReadyAttachments(db, id)
	images, err := mailboxDraftImages(db, id, html)
	if err != nil {
		return ComposeDraftState{}, err
	}
	html = draftCIDAttribute.ReplaceAllString(html, "")
	draft.BodyHTML = cidRefRe.ReplaceAllStringFunc(html, func(src string) string {
		if next := images[strings.TrimPrefix(src, "/omnimail-cid/")]; next != "" {
			return "/omnimail-cid/" + next
		}
		return ""
	})
	return saveWithUpdate(db, draft, func(tx *sql.Tx, saved ComposeDraftState) error {
		var current bool
		err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages WHERE id=? AND account_id=? AND folder='drafts' AND raw_blob_sha256=?)`,
			id, saved.AccountID, sha).Scan(&current)
		if err != nil {
			return err
		}
		if !current {
			return apperr.New(apperr.CodeInvalidInput, "草稿已更改，请重新打开")
		}
		for prior, next := range images {
			res, err := tx.Exec(`INSERT INTO draft_inline_images(id,draft_id,content_id,filename,mime_type,size_bytes,blob_sha256,created_at)
 SELECT ?,?,?,filename,mime_type,size_bytes,blob_sha256,? FROM attachments WHERE message_id=? AND id=? AND status='ready' AND blob_sha256<>''`,
				next, saved.ID, next+"@omnimail.local", saved.UpdatedAtUnixMs, id, prior)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return apperr.New(apperr.CodeInvalidInput, "暂时无法保存草稿中的图片")
			}
		}
		return nil
	})
}

func mailboxDraftImages(db *sql.DB, id, html string) (map[string]string, error) {
	refs := make(map[string]bool)
	for _, match := range cidRefRe.FindAllStringSubmatch(html, -1) {
		refs[match[1]] = true
	}
	if len(refs) == 0 {
		return nil, nil
	}
	rows, err := db.Query(`SELECT id,mime_type FROM attachments WHERE message_id=? AND status='ready' AND blob_sha256<>''`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	images := make(map[string]string)
	for rows.Next() {
		var prior, mime string
		if err = rows.Scan(&prior, &mime); err != nil {
			return nil, err
		}
		if _, allowed := allowedImageMimes[strings.ToLower(mime)]; allowed && refs[prior] {
			images[prior] = newRandomJobID("dimg")
		}
	}
	return images, rows.Err()
}
