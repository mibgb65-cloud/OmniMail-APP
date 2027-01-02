package mailimport

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"slices"

	"omnimail/internal/mailfolders"
)

// 原件来自自定义文件夹时，在同一轮导入中补回其他文字副本的位置。
// 只重读确认变动的记录，读取客户端文件时不占用数据库写事务。
func (r *foxReader) restoreFolders(ctx context.Context, snap *JobSnapshot, deps RunDeps, index *dedupIndex) error {
	readFolderHints(ctx, deps.DB, snap.AccountID, r.hints)
	ids := r.store.ApplyFolderHints(ctx, r.hints)
	for group := range slices.Chunk(ids, 128) {
		var moves []preparedMessage
		for _, id := range group {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			state, err := r.store.State(id)
			if err != nil || !index.needsContent(prepareOptions{completeCopy: true}, state.MessageID, 0) {
				continue
			}
			msg, err := r.store.Read(id)
			if err != nil || len(msg.Raw) == 0 {
				continue
			}
			sum := sha256.Sum256(msg.Raw)
			sha := hex.EncodeToString(sum[:])
			if index.HasSHA(sha) {
				moves = append(moves, preparedMessage{rawSHA: sha, rfcClean: msg.MessageID, path: msg.Label})
			}
		}
		if len(moves) == 0 {
			continue
		}
		if err := applyFoxFolders(ctx, snap, deps, moves); err != nil {
			return err
		}
	}
	return nil
}

func applyFoxFolders(ctx context.Context, snap *JobSnapshot, deps RunDeps, moves []preparedMessage) error {
	tx, err := deps.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	tree := &mailfolders.ImportTree{Account: snap.AccountID, Job: snap.JobID}
	var updates []string
	for _, m := range moves {
		changed, current, err := m.matchTextFolder(tx, tree)
		if err != nil {
			return err
		}
		if changed && !current {
			updates = append(updates, normalizeRFCKey(m.rfcClean))
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, key := range updates {
		if snap.SkippedDuplicate > 0 {
			snap.SkippedDuplicate--
		}
		snap.UpdatedCount++
		snap.TextOnlyCount++
		q := deps.missing.partial[key]
		q.textOnly, q.duplicate, q.row = true, false, deps.missing.current
		deps.missing.partial[key] = q
	}
	return nil
}

// 按同一邮箱、邮件编号和原文指纹识别文字副本。已移动、上传或正在同步的邮件保留当前位置。
func (m preparedMessage) matchTextFolder(tx *sql.Tx, tree *mailfolders.ImportTree) (changed, current bool, err error) {
	if m.rfcClean == "" {
		return false, false, nil
	}
	var id string
	err = tx.QueryRow(`SELECT min(m.id),p.job_id=? FROM messages m INDEXED BY idx_msg_rfc_id JOIN pst_messages p ON p.message_id=m.id
 WHERE m.account_id=? AND m.rfc_message_id=? AND m.raw_blob_sha256<>'' AND m.raw_blob_sha256=? AND p.folder_id=m.folder
 AND m.folder IN ('inbox','sent','drafts','spam','trash','archive')
 AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id='' AND p.text_only AND p.pending_box=''
 HAVING count(*)=1`, tree.Job, tree.Account, m.rfcClean, m.rawSHA).Scan(&id, &current)
	if err == sql.ErrNoRows {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, current, m.restoreFolder(tx, tree, id)
}
