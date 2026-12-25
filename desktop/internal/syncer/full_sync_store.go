package syncer

import (
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/security"
)

const (
	FullSyncIdle      = "idle"
	FullSyncRunning   = "running"
	FullSyncPaused    = "paused"
	FullSyncCompleted = "completed"
	FullSyncError     = "error"
)

// FullSyncStateDTO 描述单个邮箱账号后台全量历史拉取的实时与持久化状态。
type FullSyncStateDTO struct {
	AccountID           string `json:"accountId"`
	State               string `json:"state"`
	IncludeJunk         bool   `json:"includeJunk"`
	CurrentFolder       string `json:"currentFolder,omitempty"`
	CurrentFolderSynced int    `json:"currentFolderSynced,omitempty"`
	CurrentFolderTotal  int    `json:"currentFolderTotal,omitempty"`
	Phase               string `json:"phase,omitempty"`
	FetchedCount        int    `json:"fetchedCount"`
	LocalSynced         int    `json:"localSynced"`
	RemoteTotal         int    `json:"remoteTotal"`
	RemainingMailboxes  int    `json:"remainingMailboxes"`
	PendingBodies       int    `json:"pendingBodies,omitempty"`
	LastError           string `json:"lastError,omitempty"`
	StartedAt           int64  `json:"startedAt,omitempty"`
	UpdatedAt           int64  `json:"updatedAt,omitempty"`
	CompletedAt         int64  `json:"completedAt,omitempty"`
}

func (s FullSyncStateDTO) toEventPayload() events.SyncFullProgressPayload {
	return events.SyncFullProgressPayload{
		AccountID:           s.AccountID,
		State:               s.State,
		IncludeJunk:         s.IncludeJunk,
		CurrentFolder:       s.CurrentFolder,
		CurrentFolderSynced: s.CurrentFolderSynced,
		CurrentFolderTotal:  s.CurrentFolderTotal,
		Phase:               s.Phase,
		FetchedCount:        s.FetchedCount,
		LocalSynced:         s.LocalSynced,
		RemoteTotal:         s.RemoteTotal,
		RemainingMailboxes:  s.RemainingMailboxes,
		PendingBodies:       s.PendingBodies,
		LastError:           s.LastError,
		StartedAt:           s.StartedAt,
		UpdatedAt:           s.UpdatedAt,
		CompletedAt:         s.CompletedAt,
	}
}

func fullSyncAllowedFolders(includeJunk bool) map[string]bool {
	m := map[string]bool{"inbox": true, "sent": true, "archive": true, "drafts": true}
	if includeJunk {
		m["spam"] = true
		m["trash"] = true
	}
	return m
}

func listFullSyncAccountIDs(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT id FROM accounts ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if id != "" {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func loadAccountFullSyncState(db *sql.DB, accountID string) FullSyncStateDTO {
	st := FullSyncStateDTO{AccountID: accountID, State: FullSyncIdle}
	var inc int
	err := db.QueryRow(
		`SELECT state, include_junk, current_folder, fetched_count, last_error, started_at, updated_at, completed_at
		 FROM full_sync_jobs WHERE account_id=?`,
		accountID,
	).Scan(&st.State, &inc, &st.CurrentFolder, &st.FetchedCount, &st.LastError, &st.StartedAt, &st.UpdatedAt, &st.CompletedAt)
	if err == nil {
		st.IncludeJunk = inc != 0
	}
	return countFullSyncState(db, st)
}

func countFullSyncState(db *sql.DB, st FullSyncStateDTO) FullSyncStateDTO {
	st.LocalSynced, st.RemoteTotal, st.RemainingMailboxes = 0, 0, 0
	st.PendingBodies = 0
	st.CurrentFolderSynced, st.CurrentFolderTotal = 0, 0
	allowed := fullSyncAllowedFolders(st.IncludeJunk)
	rows, qErr := db.Query(`
		SELECT rm.local_folder, rm.total_count, rm.oldest_uid, rm.history_exhausted,
		       (SELECT COUNT(1) FROM messages m WHERE m.remote_mailbox_id = rm.id),
		       (SELECT COUNT(1) FROM imap_body_retries r WHERE r.mailbox_id=rm.id AND r.uid_validity=rm.uid_validity AND r.retry_at>0)
		FROM remote_mailboxes rm WHERE rm.account_id = ?`, st.AccountID)
	if qErr != nil {
		return st
	}
	defer rows.Close()
	totalBoxes := 0
	for rows.Next() {
		var folder string
		var total, oldest, exhausted, localCnt, pending int
		if rows.Scan(&folder, &total, &oldest, &exhausted, &localCnt, &pending) != nil {
			return st
		}
		if st.CurrentFolder != "" && folder == st.CurrentFolder {
			st.CurrentFolderTotal += total
		}
		if !allowed[strings.ToLower(strings.TrimSpace(folder))] {
			continue
		}
		totalBoxes++
		st.RemoteTotal += total
		st.LocalSynced += localCnt
		st.PendingBodies += pending
		if exhausted == 0 && total > 0 && (oldest > 1 || total > localCnt) {
			st.RemainingMailboxes++
		}
	}
	if rows.Err() != nil {
		return st
	}
	rows.Close()
	if st.CurrentFolder != "" {
		_ = db.QueryRow(`SELECT COUNT(1) FROM messages WHERE account_id=? AND folder=?`, st.AccountID, st.CurrentFolder).
			Scan(&st.CurrentFolderSynced)
		if st.CurrentFolderTotal > 0 {
			st.CurrentFolderTotal = max(st.CurrentFolderTotal, st.CurrentFolderSynced)
		}
	}
	if st.LocalSynced > st.RemoteTotal && st.RemoteTotal > 0 {
		st.RemoteTotal = st.LocalSynced
	}
	if st.State == FullSyncIdle && totalBoxes > 0 && st.RemainingMailboxes == 0 && st.RemoteTotal > 0 {
		st.State = FullSyncCompleted
	}
	return st
}

func saveFullSyncJob(db *sql.DB, st FullSyncStateDTO) error {
	now := time.Now().UnixMilli()
	if st.UpdatedAt == 0 {
		st.UpdatedAt = now
	}
	inc := 0
	if st.IncludeJunk {
		inc = 1
	}
	cleanErr := strings.TrimSpace(security.RedactSensitive(st.LastError))
	_, err := db.Exec(`
		INSERT INTO full_sync_jobs(account_id, state, include_junk, current_folder, fetched_count, last_error, started_at, updated_at, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id) DO UPDATE SET
			state=excluded.state,
			include_junk=excluded.include_junk,
			current_folder=excluded.current_folder,
			fetched_count=excluded.fetched_count,
			last_error=excluded.last_error,
			started_at=excluded.started_at,
			updated_at=excluded.updated_at,
			completed_at=excluded.completed_at`,
		st.AccountID, st.State, inc, st.CurrentFolder, st.FetchedCount, cleanErr, st.StartedAt, st.UpdatedAt, st.CompletedAt,
	)
	return err
}
