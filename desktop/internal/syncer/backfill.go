package syncer

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

func listBackfillMailboxes(ctx context.Context, db *sql.DB, accountID, folder string) ([]backfillMailboxRow, error) {
	query := `
		SELECT rm.id, rm.account_id, rm.remote_name, rm.local_folder,
		       rm.uid_validity, rm.oldest_uid, rm.last_uid, rm.total_count, rm.remote_id
		FROM remote_mailboxes rm
		WHERE rm.local_folder = ? AND rm.history_exhausted = 0`
	args := []any{folder}
	if accountID != "" {
		query += ` AND rm.account_id = ?`
		args = append(args, accountID)
	}
	query += `
		ORDER BY COALESCE((SELECT MIN(m.received_at) FROM messages m WHERE m.remote_mailbox_id = rm.id), 0) DESC,
		         rm.total_count DESC`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []backfillMailboxRow
	for rows.Next() {
		var r backfillMailboxRow
		if err := rows.Scan(
			&r.ID, &r.AccountID, &r.RemoteName, &r.LocalFolder,
			&r.UIDValidity, &r.OldestUID, &r.LastUID, &r.TotalCount, &r.RemoteID,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// LoadOlderMessages 按需向远端 IMAP 服务器回溯拉取早于本地 oldest_uid 的历史邮件并入库。
func (m *Manager) LoadOlderMessages(
	ctx context.Context,
	accountID string,
	folder string,
	limit int,
) (LoadOlderResult, error) {
	effFolder := normalizeBackfillFolder(folder)
	accID := strings.TrimSpace(accountID)
	if !isBackfillableFolder(effFolder) {
		return LoadOlderResult{HasRemoteMore: false}, nil
	}
	limit = normalizeBackfillLimit(limit)

	m.mu.Lock()
	sess := m.sess
	tm := m.tm
	hooks := m.hooks
	bus := m.bus
	m.mu.Unlock()
	if sess == nil {
		return LoadOlderResult{}, apperr.New(apperr.CodeInternal, "当前工作空间尚未就绪")
	}

	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
	}
	runCtx, stopWatch := context.WithCancel(ctx)
	defer stopWatch()
	stopSessionWatch := context.AfterFunc(sess.Ctx, stopWatch)
	defer stopSessionWatch()

	candidates, err := listBackfillMailboxes(runCtx, sess.DB, accID, effFolder)
	if err != nil {
		return LoadOlderResult{}, err
	}

	remaining := limit
	totalFetched := 0
	var firstErr error
	for _, mb := range candidates {
		if remaining <= 0 {
			break
		}
		if err := runCtx.Err(); err != nil {
			firstErr = err
			break
		}
		unlock, err := m.lockBackfill(runCtx, mb.ID)
		if err != nil {
			firstErr = err
			break
		}
		var step backfillStep
		current, err := loadBackfillMailbox(runCtx, sess.DB, mb.ID)
		if err == nil && !current.Exhausted {
			if current.RemoteID != "" {
				err = backfillJMAPFolder(runCtx, sess, hooks, current, remaining, step.merge)
			} else {
				download := newIMAPDownload(bus, current.AccountID, "older")
				err = backfillSingleMailboxIMAP(runCtx, sess, tm, hooks, current, remaining, download, step.merge)
				download.close()
			}
		}
		unlock()
		if step.queued {
			emitBodyQueueProgress(bus, sess.DB, mb.AccountID)
		}
		totalFetched += step.created
		remaining -= step.created
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	var accFilter []string
	if accID != "" {
		accFilter = []string{accID}
	}
	st := search.ComputeRemoteMoreForFolder(sess.DB, accFilter, effFolder)
	res := LoadOlderResult{
		FetchedCount:  totalFetched,
		HasRemoteMore: st.HasRemoteMore,
		RemoteTotal:   st.RemoteTotalCount,
		LocalSynced:   st.LocalSyncedCount,
	}
	if totalFetched > 0 {
		m.notifyTrayUnread()
		return res, nil
	}
	return res, firstErr
}
