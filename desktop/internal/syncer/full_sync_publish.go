package syncer

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode"

	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
	"omnimail/internal/security"
)

const fullSyncDeltaInterval = 2 * time.Second

func (m *Manager) fullSyncState(sess *profilemgr.Session, id string) FullSyncStateDTO {
	m.mu.Lock()
	st, ok := m.fullSyncSnapshots[id]
	ok = ok && m.sess == sess
	m.mu.Unlock()
	if ok {
		return countFullSyncState(sess.DB, st)
	}
	return loadAccountFullSyncState(sess.DB, id)
}

func (m *Manager) listFullSyncStates(sess *profilemgr.Session) ([]FullSyncStateDTO, error) {
	ids, err := listFullSyncAccountIDs(sess.DB)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	if m.sess != sess {
		m.mu.Unlock()
		return nil, context.Canceled
	}
	// 对正在运行的瞬态和未能持久化的终态以内存快照为准。
	states := make([]FullSyncStateDTO, len(ids))
	for i, id := range ids {
		states[i] = m.fullSyncSnapshots[id]
	}
	m.mu.Unlock()
	for i, st := range states {
		if st.AccountID == "" {
			states[i] = loadAccountFullSyncState(sess.DB, ids[i])
		} else {
			states[i] = countFullSyncState(sess.DB, st)
		}
	}
	return states, nil
}

func (m *Manager) publishFullSyncState(sess *profilemgr.Session, st *FullSyncStateDTO) error {
	if !m.isFullSyncSession(sess) {
		return context.Canceled
	}
	st.UpdatedAt = max(time.Now().UnixMilli(), st.UpdatedAt+1)
	if st.State == FullSyncRunning && st.StartedAt == 0 {
		st.StartedAt = st.UpdatedAt
	}
	st.LastError = shortFullSyncError(st.LastError)
	err := saveFullSyncJob(sess.DB, *st)
	snapshot := countFullSyncState(sess.DB, *st)
	m.mu.Lock()
	if m.sess != sess || sess.Ctx.Err() != nil {
		m.mu.Unlock()
		return context.Canceled
	}
	if m.fullSyncSnapshots == nil {
		m.fullSyncSnapshots = make(map[string]FullSyncStateDTO)
	}
	m.fullSyncSnapshots[st.AccountID] = snapshot
	m.mu.Unlock()
	if m.bus != nil && m.isFullSyncSession(sess) {
		m.bus.Emit(events.SyncFullProgress, snapshot.toEventPayload())
	}
	return err
}

func (m *Manager) isFullSyncSession(sess *profilemgr.Session) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sess == sess && sess.Ctx.Err() == nil
}

func (m *Manager) finishFullSyncRun(sess *profilemgr.Session, st *FullSyncStateDTO, state, reason string) {
	st.State, st.CurrentFolder, st.Phase, st.LastError = state, "", "", reason
	if state == FullSyncCompleted {
		st.CompletedAt = time.Now().UnixMilli()
	}
	if err := m.publishFullSyncState(sess, st); err != nil && m.isFullSyncSession(sess) {
		// 保留真实终态，不以旧的持久化 running 记录覆盖；详细错误只进入脱敏日志。
		AppendSyncLog(sess.DB, sess.ProfileDir, st.AccountID, "", "error", "full-sync", 0, "无法持久化全量同步终态", err.Error())
	}
}

func shortFullSyncError(raw string) string {
	clean := strings.Join(strings.Fields(security.RedactSensitive(raw)), " ")
	if clean == "" {
		return ""
	}
	if needsFullSyncReasonFallback(clean) {
		return friendlySyncReason(errors.New(clean))
	}
	r := []rune(clean)
	return string(r[:min(len(r), 240)])
}

func needsFullSyncReasonFallback(clean string) bool {
	if strings.HasPrefix(clean, "[ERR_") {
		return true
	}
	low := strings.ToLower(clean)
	for _, kw := range []string{
		"select ", "uid search", "uid fetch", "login ", "fetch ",
		"no space left", "disk full", "timeout", "timed out", "deadline exceeded",
		"eof", "connection reset", "broken pipe", "connection refused", "no such host",
		"authenticationfailed", "invalid credentials", "bad credentials", "authenticate failed", "failed",
	} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	for _, r := range clean {
		if unicode.Is(unicode.Han, r) {
			return false
		}
	}
	return true
}

type historyPublisher struct {
	m         *Manager
	sess      *profilemgr.Session
	accountID string
	mu        sync.Mutex
	last      time.Time
	timer     *time.Timer
	pending   backfillStep
}

func (p *historyPublisher) record(step backfillStep) {
	if len(step.folders) == 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, f := range step.folders {
		p.pending.addFolder(f)
	}
	wait := fullSyncDeltaInterval - time.Since(p.last)
	if wait <= 0 {
		p.flushLocked()
	} else if p.timer == nil {
		// 下一个 IMAP 分片可能很慢，不能等它完成才发出本分片已经提交的变更。
		p.timer = time.AfterFunc(wait, p.flush)
	}
}

func (p *historyPublisher) flush() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.flushLocked()
}

func (p *historyPublisher) flushLocked() {
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	if len(p.pending.folders) == 0 || p.m.bus == nil || !p.m.isFullSyncSession(p.sess) {
		return
	}
	counts, _ := search.GetFolderCounts(p.sess.DB, "")
	if p.m.isFullSyncSession(p.sess) {
		p.m.bus.Emit(events.MailDelta, events.MailDeltaPayload{
			AccountID: p.accountID, HistoryFolders: p.pending.folders, FolderCounts: counts.Counts,
		})
	}
	p.last, p.pending = time.Now(), backfillStep{}
}
