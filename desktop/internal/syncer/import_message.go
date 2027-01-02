package syncer

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

// 重建的邮件可能缺少编号，或在旧版中保存了无法读回的编号。只改上传副本，
// 防止重复的 Message-ID 令断线后的服务器查询和正常收信认领不同的记录。
func importUploadCopy(raw []byte, id string) []byte {
	if !strings.HasSuffix(id, "@omnimail.invalid") {
		return raw
	}
	header := mailproto.ExtractRawHeaderBlock(raw)
	if ids := mailproto.ExtractRawHeaderValues(header, "Message-ID"); len(ids) == 1 && ids[0] == "<"+id+">" {
		return raw
	}
	var out bytes.Buffer
	out.Grow(len(raw) + len(id) + 16)
	out.WriteString("Message-ID: <" + id + ">\r\n")
	skip := false
	for len(raw) > 0 {
		line, rest, more := bytes.Cut(raw, []byte("\n"))
		if len(line) == 0 || bytes.Equal(line, []byte("\r")) {
			out.Write(raw)
			break
		}
		if line[0] != ' ' && line[0] != '\t' {
			key, _, ok := bytes.Cut(line, []byte(":"))
			skip = ok && bytes.EqualFold(bytes.TrimSpace(key), []byte("Message-ID"))
		}
		if !skip {
			out.Write(line)
			if more {
				out.WriteByte('\n')
			}
		}
		raw = rest
	}
	return out.Bytes()
}

// 没有有效编号的原件在上传时会补写邮件头。断线重试时需与实际上传的副本比较。
func sameUpload(blobs *storage.BlobStore, localSHA, remoteSHA, rfc string) bool {
	if localSHA == remoteSHA {
		return localSHA != ""
	}
	if blobs == nil || remoteSHA == "" || !strings.HasSuffix(rfc, "@omnimail.invalid") {
		return false
	}
	raw, err := blobs.GetRawEML(localSHA)
	if err != nil || len(raw) == 0 {
		return false
	}
	digest := sha256.Sum256(importUploadCopy(raw, rfc))
	return hex.EncodeToString(digest[:]) == remoteSHA
}

// 大邮件通常只取正文。若当前目录中有待补齐或正同步到此处的导入邮件，需要完整原件才能核对
// 每份附件并复用原记录，避免常规收信抢先写入另一份只有附件名称的邮件。
func needsImportOriginal(db *sql.DB, account, folder string, p *mailproto.ParsedEmail, size int64) bool {
	if db == nil || p.RFCMessageID == "" || p.Sender.Email == "" || size > 100<<20 {
		return false
	}
	var match bool
	err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages m INDEXED BY idx_msg_rfc_id
 JOIN pst_messages p ON p.message_id=m.id WHERE m.account_id=? AND (m.folder=? OR p.pending_box IN
 (SELECT id FROM remote_mailboxes WHERE account_id=m.account_id AND local_folder=?)) AND m.rfc_message_id=?
 AND m.sender_email=? COLLATE NOCASE AND m.sent_at/1000=? AND (p.text_only OR p.incomplete OR p.pending_box<>'') AND `+pendingImport+`)`,
		account, folder, folder, p.RFCMessageID, p.Sender.Email, p.SentAt.Unix()).Scan(&match)
	return err == nil && match
}

// 与普通收信共用事务。即使 APPEND 的响应丢失，指纹不同时仍需核对信封、正文和已有附件。
func matchReceivedImport(tx *sql.Tx, blobs *storage.BlobStore, in IngestInput, rfc string, body receivedBody) (string, error) {
	if in.RemoteUID == 0 || in.RemoteMailboxID == "" || in.RemoteMsgID != "" || (rfc == "" && body.SHA == "") {
		return "", nil
	}
	var id, localSHA, source string
	var validity uint32
	err := tx.QueryRow(`SELECT min(m.id),b.uid_validity,m.raw_blob_sha256,m.folder
 FROM messages m JOIN pst_messages p ON p.message_id=m.id
 JOIN remote_mailboxes b ON b.account_id=m.account_id AND b.id=? AND b.local_folder=?
 WHERE m.account_id=? AND m.rfc_message_id=? AND `+pendingImport+` AND
 ((p.pending_box=b.id AND m.folder=p.folder_id AND m.rfc_message_id<>'') OR (p.pending_box='' AND b.local_folder=m.folder AND (m.raw_blob_sha256=?
 OR (m.rfc_message_id<>'' AND m.sender_email=? COLLATE NOCASE AND m.sent_at/1000=?)))) HAVING count(*)=1`,
		in.RemoteMailboxID, in.Folder, in.AccountID, rfc, body.SHA, in.Parsed.Sender.Email, in.Parsed.SentAt.Unix()).Scan(&id, &validity, &localSHA, &source)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if in.expectedUIDValidity != nil && validity != *in.expectedUIDValidity {
		return "", errBackfillMailboxChanged
	}
	if !sameUpload(blobs, localSHA, body.SHA, rfc) {
		local := in
		local.Folder = source
		if ok, err := body.matchOriginal(tx, local, id); err != nil || !ok {
			return "", err
		}
	}
	folder := pstFolder{id: source, cloud: in.Folder, remote: strings.TrimPrefix(in.RemoteMailboxID, in.AccountID+":")}
	if err = bindImportTx(tx, in.AccountID, id, folder, imap.UID(in.RemoteUID), validity); err != nil {
		return "", err
	}
	return id, nil
}
