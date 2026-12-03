package syncer

import (
	"database/sql"
	"sort"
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
	AccountID          string `json:"accountId"`
	State              string `json:"state"`
	IncludeJunk        bool   `json:"includeJunk"`
	CurrentFolder      string `json:"currentFolder,omitempty"`
	FetchedCount       int    `json:"fetchedCount"`
	LocalSynced        int    `json:"localSynced"`
	RemoteTotal        int    `json:"remoteTotal"`
	RemainingMailboxes int    `json:"remainingMailboxes"`
	LastError          string `json:"lastError,omitempty"`
	StartedAt          int64  `json:"startedAt,omitempty"`
	UpdatedAt          int64  `json:"updatedAt,omitempty"`
	CompletedAt        int64  `json:"completedAt,omitempty"`
}

func (s FullSyncStateDTO) toEventPayload() events.SyncFullProgressPayload {
	return events.SyncFullProgressPayload{
		AccountID:          s.AccountID,
		State:              s.State,
		IncludeJunk:        s.IncludeJunk,
		CurrentFolder:      s.CurrentFolder,
		FetchedCount:       s.FetchedCount,
		LocalSynced:        s.LocalSynced,
		RemoteTotal:        s.RemoteTotal,
		RemainingMailboxes: s.RemainingMailboxes,
		LastError:          s.LastError,
		StartedAt:          s.StartedAt,
		UpdatedAt:          s.UpdatedAt,
		CompletedAt:        s.CompletedAt,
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

func listFullSyncStates(db *sql.DB) ([]FullSyncStateDTO, error) {
	rows, err := db.Query(`SELECT id FROM accounts ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil && id != "" {
			ids = append(ids, id)
		}
	}
	out := make([]FullSyncStateDTO, 0, len(ids))
	for _, id := range ids {
		out = append(out, loadAccountFullSyncState(db, id))
	}
	return out, nil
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
	allowed := fullSyncAllowedFolders(st.IncludeJunk)
	rows, qErr := db.Query(`
		SELECT rm.local_folder, rm.total_count, rm.oldest_uid, rm.history_exhausted,
		       (SELECT COUNT(1) FROM messages m WHERE m.remote_mailbox_id = rm.id)
		FROM remote_mailboxes rm WHERE rm.account_id = ?`, accountID)
	if qErr != nil {
		return st
	}
	defer rows.Close()
	totalBoxes := 0
	for rows.Next() {
		var folder string
		var total, oldest, exhausted, localCnt int
		if rows.Scan(&folder, &total, &oldest, &exhausted, &localCnt) != nil {
			continue
		}
		if !allowed[strings.ToLower(strings.TrimSpace(folder))] {
			continue
		}
		totalBoxes++
		st.RemoteTotal += total
		st.LocalSynced += localCnt
		if exhausted == 0 && total > 0 && (oldest > 1 || total > localCnt) {
			st.RemainingMailboxes++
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

func saveFullSyncJob(db *sql.DB, st FullSyncStateDTO) {
	now := time.Now().UnixMilli()
	if st.UpdatedAt == 0 {
		st.UpdatedAt = now
	}
	inc := 0
	if st.IncludeJunk {
		inc = 1
	}
	cleanErr := strings.TrimSpace(security.RedactSensitive(st.LastError))
	_, _ = db.Exec(`
		INSERT INTO full_sync_jobs(account_id, state, include_junk, current_folder, fetched_count, last_error, started_at, updated_at, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id) DO UPDATE SET
			state=excluded.state,
			include_junk=excluded.include_junk,
			current_folder=excluded.current_folder,
			fetched_count=excluded.fetched_count,
			last_error=excluded.last_error,
			started_at=CASE WHEN excluded.started_at > 0 THEN excluded.started_at ELSE full_sync_jobs.started_at END,
			updated_at=excluded.updated_at,
			completed_at=excluded.completed_at`,
		st.AccountID, st.State, inc, st.CurrentFolder, st.FetchedCount, cleanErr, st.StartedAt, st.UpdatedAt, st.CompletedAt,
	)
}

func pickNextFullSyncMailbox(db *sql.DB, accountID string, includeJunk bool) (backfillMailboxRow, bool) {
	allowed := fullSyncAllowedFolders(includeJunk)
	rows, err := db.Query(`
		SELECT id, account_id, remote_name, local_folder, uid_validity, oldest_uid, last_uid, total_count, remote_id
		FROM remote_mailboxes
		WHERE account_id = ? AND history_exhausted = 0`, accountID)
	if err != nil {
		return backfillMailboxRow{}, false
	}
	defer rows.Close()
	var cands []backfillMailboxRow
	for rows.Next() {
		var r backfillMailboxRow
		if rows.Scan(&r.ID, &r.AccountID, &r.RemoteName, &r.LocalFolder, &r.UIDValidity, &r.OldestUID, &r.LastUID, &r.TotalCount, &r.RemoteID) != nil {
			continue
		}
		if !allowed[strings.ToLower(strings.TrimSpace(r.LocalFolder))] {
			continue
		}
		cands = append(cands, r)
	}
	if len(cands) == 0 {
		return backfillMailboxRow{}, false
	}
	sort.SliceStable(cands, func(i, j int) bool {
		pi, pj := folderPriority(cands[i].LocalFolder), folderPriority(cands[j].LocalFolder)
		if pi != pj {
			return pi < pj
		}
		return cands[i].TotalCount > cands[j].TotalCount
	})
	return cands[0], true
}
