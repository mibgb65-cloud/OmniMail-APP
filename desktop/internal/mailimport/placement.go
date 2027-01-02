package mailimport

import (
	"database/sql"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
)

func (m preparedMessage) origin() (kind, key string) {
	if m.pst != nil {
		return "pst", m.pst.key
	}
	return "mail", m.rawSHA
}

func (m preparedMessage) destination(tx *sql.Tx, tree *mailfolders.ImportTree, fallback string) (string, error) {
	if m.path == "" {
		return fallback, nil
	}
	kind, _ := m.origin()
	return tree.Resolve(tx, m.path, kind)
}

func (m preparedMessage) record(tx *sql.Tx, job, folder string) error {
	kind, key := m.origin()
	_, err := tx.Exec(`INSERT INTO pst_messages(message_id,folder_id,fingerprint,job_id,kind,text_only,incomplete)
 VALUES(?,?,?,?,?,?,?)`, m.msgID, folder, key, job, kind, m.flags.textOnly, m.flags.incomplete)
	if err == nil && m.original != nil {
		err = m.original.Bind(tx, m.msgID)
	}
	return err
}

// 早期 Outlook 构建的邮件可能无法读回 Message-ID。按同一账户的稳定指纹识别，
// 只有唯一且尚未上传的副本可补写编号，保留用户整理过的位置和原件。
func (d *dedupIndex) hasLegacyPST(key string) bool {
	if d == nil || !d.enabled || key == "" {
		return false
	}
	_, ok := d.legacy["pst:"+key]
	return ok
}

func (m preparedMessage) matchOutlook(tx *sql.Tx, tree *mailfolders.ImportTree, dedup *dedupIndex) error {
	if dedup.hasLegacyPST(m.pst.key) {
		id := dedup.legacy["pst:"+m.pst.key]
		if id == "" {
			return nil
		}
		if m.rfcClean != "" && !dedup.HasRFC(m.rfcClean) {
			res, err := tx.Exec(`UPDATE messages SET rfc_message_id=? WHERE id=? AND account_id=? AND rfc_message_id=''
 AND remote_uid=0 AND remote_mailbox_id='' AND remote_msg_id='' AND EXISTS(SELECT 1 FROM pst_messages p
 WHERE p.message_id=messages.id AND p.kind='pst' AND p.fingerprint=? AND p.pending_box='')`, m.rfcClean, id, tree.Account, m.pst.key)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				dedup.markImported(m.rfcClean, "")
			}
		}
	}
	_, err := tx.Exec(`UPDATE pst_messages SET job_id=? WHERE message_id=(
 SELECT p.message_id FROM pst_messages p CROSS JOIN messages m ON m.id=p.message_id
 WHERE m.account_id=? AND p.kind='pst' AND p.fingerprint=? AND m.folder=p.folder_id AND m.remote_uid=0
 AND m.remote_mailbox_id='' AND m.remote_msg_id='' ORDER BY p.message_id LIMIT 1)`, tree.Job, tree.Account, m.pst.key)
	return err
}

func (m preparedMessage) matchExisting(tx *sql.Tx, tree *mailfolders.ImportTree, snap *JobSnapshot, dedup *dedupIndex) (bool, error) {
	if m.msgID != "" && !m.flags.incomplete && !m.flags.textOnly && m.rfcClean != "" {
		if ok, err := m.restoreContent(tx, tree, snap.UploadRequested && m.pst != nil); ok || err != nil {
			return ok, err
		}
	}
	if m.original != nil {
		return false, nil
	}
	if m.pst != nil {
		return false, m.matchOutlook(tx, tree, dedup)
	}
	if m.path == "" || m.rawSHA == "" {
		return false, nil
	}
	if m.flags.textOnly && importpath.Role(m.path) == "" {
		changed, _, err := m.matchTextFolder(tx, tree)
		if changed || err != nil {
			return changed, err
		}
	}
	// 旧版没有来源记录。仅在原文完全相同或重建后的信封、时间和正文均匹配时补登记。
	const query = `SELECT id,raw_blob_sha256 FROM messages m WHERE account_id=? AND folder='archive' AND remote_uid=0
 AND remote_mailbox_id='' AND remote_msg_id='' AND NOT EXISTS(SELECT 1 FROM pst_messages WHERE message_id=m.id) AND id=? AND `
	var id, sha string
	err := sql.ErrNoRows
	if key := dedup.legacy["sha:"+m.rawSHA]; key != "" {
		err = tx.QueryRow(query+"raw_blob_sha256=?", tree.Account, key, m.rawSHA).Scan(&id, &sha)
	}
	key := dedup.legacy["id:"+normalizeRFCKey(m.rfcClean)]
	if err == sql.ErrNoRows && key != "" && m.parsed != nil && m.parsed.BodyText != "" {
		err = tx.QueryRow(query+"sender_email=? AND subject=? AND sent_at/1000=? AND body_text=?",
			tree.Account, key, m.parsed.Sender.Email, m.parsed.Subject, m.parsed.SentAt.Unix(), m.parsed.BodyText).Scan(&id, &sha)
	}
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	target, err := m.destination(tx, tree, snap.TargetFolder)
	if err != nil {
		return false, err
	}
	if err = changeImportFolder(tx, id, target, m.rfcClean); err != nil {
		return false, err
	}
	previous := m
	previous.msgID, previous.rawSHA = id, sha
	if err = previous.record(tx, tree.Job, target); err != nil {
		return false, err
	}
	if m.rawSHA != sha && len(m.attachments) > 0 {
		return true, m.restoreLegacyFiles(tx, id, tree.Job)
	}
	return true, nil
}

// Foxmail 的系统分类也包含已移入自定义目录的邮件。仅当邮件仍在原分类，
// 且同一邮箱中新发现的原件或交叉核对的目录能确定归属时，才恢复原有目录。
func (m preparedMessage) restoreFolder(tx *sql.Tx, tree *mailfolders.ImportTree, id string) error {
	target, err := m.destination(tx, tree, "inbox")
	if err != nil {
		return err
	}
	if err = changeImportFolder(tx, id, target, ""); err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE pst_messages SET folder_id=?,job_id=? WHERE message_id=?", target, tree.Job, id)
	return err
}

// 移入或移出垃圾邮件、回收站时，会话的未读数也要同步更新。
func changeImportFolder(tx *sql.Tx, id, target, rfcID string) error {
	var thread string
	err := tx.QueryRow(`UPDATE messages SET folder=?,rfc_message_id=coalesce(nullif(rfc_message_id,''),?)
 WHERE id=? RETURNING thread_id`, target, rfcID, id).Scan(&thread)
	if err == nil {
		err = mailproto.RefreshThreadStats(tx, thread)
	}
	return err
}
