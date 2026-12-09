package syncer

import (
	"database/sql"

	"omnimail/internal/profilemgr"
)

func (m *Manager) resumePersistedFullSyncs(sess *profilemgr.Session) {
	m.fullSyncControl.Lock()
	defer m.fullSyncControl.Unlock()
	pending, err := listResumableFullSyncs(sess.DB)
	if err != nil {
		return
	}
	for _, st := range pending {
		if err := m.launchFullSyncForAccount(sess, st.AccountID, st.IncludeJunk); err != nil && sess.Ctx.Err() == nil {
			AppendSyncLog(sess.DB, sess.ProfileDir, st.AccountID, "", "error", "full-sync", 0, "恢复历史同步失败", err.Error())
		}
	}
}

func listResumableFullSyncs(db *sql.DB) ([]FullSyncStateDTO, error) {
	rows, err := db.Query(`SELECT account_id, include_junk FROM full_sync_jobs WHERE state=?`, FullSyncRunning)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pending []FullSyncStateDTO
	for rows.Next() {
		var st FullSyncStateDTO
		if err := rows.Scan(&st.AccountID, &st.IncludeJunk); err != nil {
			return nil, err
		}
		pending = append(pending, st)
	}
	return pending, rows.Err()
}

func (m *Manager) restartFullSyncForAccounts(sess *profilemgr.Session, ids []string) {
	if sess == nil || len(ids) == 0 {
		return
	}
	for _, id := range ids {
		m.mu.Lock()
		r := m.fullSyncJobs[id]
		if r != nil {
			r.cancel()
		}
		m.mu.Unlock()
		if r != nil {
			<-r.done
		}
		var includeJunk bool
		var state string
		if err := sess.DB.QueryRow(`SELECT state, include_junk FROM full_sync_jobs WHERE account_id=?`, id).Scan(&state, &includeJunk); err == nil && state == string(FullSyncRunning) {
			m.fullSyncControl.Lock()
			if m.sess == sess && sess.Ctx.Err() == nil {
				_ = m.launchFullSyncForAccount(sess, id, includeJunk)
			}
			m.fullSyncControl.Unlock()
		}
	}
}
