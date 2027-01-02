package syncer

import (
	"database/sql"
	"encoding/json"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

// COPY 或 MOVE 成功但未返回新 UID 时，操作先排队，目标目录回读后再执行。
const hasIMAPBinding = `(remote_mailbox_id<>'' AND (remote_uid>0 OR
 (remote_uid=0 AND remote_msg_id='' AND (rfc_message_id<>'' OR raw_blob_sha256<>'') AND EXISTS (
 SELECT 1 FROM remote_mailboxes b WHERE b.id=messages.remote_mailbox_id AND b.account_id=messages.account_id))))`

func enqueueMessageOps(tx *sql.Tx, mailIDs []string, opType, targetFolder string) error {
	raw, err := json.Marshal(mailIDs)
	if err != nil {
		return err
	}
	opposites := map[string]string{"mark_read": "mark_unread", "mark_unread": "mark_read", "star": "unstar", "unstar": "star"}
	if opposite, ok := opposites[opType]; ok {
		_, err = tx.Exec(`DELETE FROM imap_op_queue WHERE (account_id,message_id) IN
		 (SELECT account_id,id FROM messages WHERE id IN (SELECT value FROM json_each(?))) AND op_type IN (?,?)`, string(raw), opType, opposite)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(`INSERT INTO imap_op_queue(account_id,message_id,remote_mailbox,remote_uid,remote_msg_id,op_type,target_folder,created_at)
	SELECT account_id,id,substr(remote_mailbox_id,instr(remote_mailbox_id,':')+1),remote_uid,remote_msg_id,?,?,?
	FROM messages WHERE id IN (SELECT value FROM json_each(?)) AND (remote_msg_id<>'' OR
	 (`+hasIMAPBinding+` AND (remote_uid>0 OR ?<>'delete_perm')))`,
		opType, targetFolder, time.Now().UnixMilli(), string(raw), opType)
	return err
}

func refreshThreadsByMailIDs(tx *sql.Tx, mailIDs []string) {
	seen := make(map[string]bool)
	for _, mid := range mailIDs {
		var tid string
		if tx.QueryRow(`SELECT thread_id FROM messages WHERE id=?`, mid).Scan(&tid) == nil && tid != "" && !seen[tid] {
			seen[tid] = true
			_ = mailproto.RefreshThreadStats(tx, tid)
		}
	}
}

func MarkReadLocalAndQueue(db *sql.DB, mailIDs []string, isRead bool) ([]string, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	accs, err := MarkReadTx(tx, mailIDs, isRead)
	if err != nil {
		return nil, err
	}
	return accs, tx.Commit()
}

func MarkReadTx(tx *sql.Tx, mailIDs []string, isRead bool) ([]string, error) {
	unreadVal := 1
	op := "mark_unread"
	if isRead {
		unreadVal = 0
		op = "mark_read"
	}
	raw, _ := json.Marshal(mailIDs)
	rows, err := tx.Query(`SELECT id,account_id,thread_id FROM messages WHERE id IN(SELECT value FROM json_each(?))`, string(raw))
	if err != nil {
		return nil, err
	}
	_, accs, err := applyReadRows(tx, rows, unreadVal, op)
	return accs, err
}

func ToggleStarLocalAndQueue(db *sql.DB, mailIDs []string, isStarred bool) ([]string, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	accs, err := SetStarTx(tx, mailIDs, isStarred)
	if err != nil {
		return nil, err
	}
	return accs, tx.Commit()
}

func SetStarTx(tx *sql.Tx, mailIDs []string, isStarred bool) ([]string, error) {
	val := boolToInt(isStarred)
	op := "unstar"
	if isStarred {
		op = "star"
	}
	accSet := make(map[string]bool)
	for _, id := range mailIDs {
		if _, err := tx.Exec(`UPDATE messages SET is_starred=? WHERE id=?`, val, id); err != nil {
			return nil, err
		}
		var aid string
		if tx.QueryRow(`SELECT account_id FROM messages WHERE id=?`, id).Scan(&aid) == nil && aid != "" {
			accSet[aid] = true
		}
	}
	if err := enqueueMessageOps(tx, mailIDs, op, ""); err != nil {
		return nil, err
	}
	refreshThreadsByMailIDs(tx, mailIDs)
	return mapKeys(accSet), nil
}

func MoveFolderLocalAndQueue(db *sql.DB, mailIDs []string, targetFolder string) ([]string, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	accs, err := MoveMessagesTx(tx, mailIDs, targetFolder)
	if err != nil {
		return nil, err
	}
	return accs, tx.Commit()
}

func DeletePermanentlyLocalAndQueue(db *sql.DB, mailIDs []string) ([]string, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	accSet := make(map[string]bool)
	tids := make(map[string]bool)
	defer tx.Rollback()
	if err = checkImportPending(tx, mailIDs); err != nil {
		return nil, err
	}
	if err := enqueueMessageOps(tx, mailIDs, "delete_perm", ""); err != nil {
		return nil, err
	}
	for _, id := range mailIDs {
		var aid, tid string
		_ = tx.QueryRow(`SELECT account_id, thread_id FROM messages WHERE id=?`, id).Scan(&aid, &tid)
		if aid != "" {
			accSet[aid] = true
		}
		if tid != "" {
			tids[tid] = true
		}
		if _, err := tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, id); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(`DELETE FROM messages WHERE id=?`, id); err != nil {
			return nil, err
		}
		deleteLocalDraftRecord(tx, id)
	}
	for tid := range tids {
		_ = mailproto.RefreshThreadStats(tx, tid)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return mapKeys(accSet), nil
}

func checkImportPending(tx *sql.Tx, mailIDs []string) error {
	raw, err := json.Marshal(mailIDs)
	if err != nil {
		return err
	}
	var pending bool
	if err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pst_messages WHERE pending_box<>'' AND message_id IN (SELECT value FROM json_each(?)))`, string(raw)).Scan(&pending); err != nil {
		return err
	}
	if pending {
		return apperr.New(apperr.CodeInvalidInput, "请等邮件同步完成后再操作")
	}
	return nil
}
