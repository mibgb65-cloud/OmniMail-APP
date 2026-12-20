package mailimport

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

var importJobSeq atomic.Uint64

// Manager 协调当前工作空间的批量邮件导入任务（单活跃任务、支持取消、工作空间切换自动中止）。
type Manager struct {
	mu      sync.Mutex
	bus     *events.Bus
	sess    *profilemgr.Session
	cancel  context.CancelFunc
	done    chan struct{}
	current JobSnapshot
}

func NewManager(bus *events.Bus) *Manager {
	return &Manager{
		bus:     bus,
		current: JobSnapshot{Status: StatusIdle},
	}
}

func (m *Manager) OnSessionOpened(sess *profilemgr.Session) {
	m.mu.Lock()
	m.stopRunningUnlocked()
	m.sess = sess
	m.current = JobSnapshot{Status: StatusIdle}
	m.mu.Unlock()
}

func (m *Manager) OnSessionClosing(sess *profilemgr.Session) {
	m.mu.Lock()
	var wait chan struct{}
	if m.sess != nil && sess != nil && m.sess.Meta.ID == sess.Meta.ID {
		wait = m.stopRunningUnlocked()
		m.sess = nil
	}
	m.mu.Unlock()
	if wait != nil {
		<-wait
	}
}

func (m *Manager) OnSettingsChanged(_ *profilemgr.Session, _ config.AppSettings) {}

func (m *Manager) stopRunningUnlocked() chan struct{} {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	return m.done
}

// Start 启动后台批量导入任务，若已有运行中任务则返回错误。
func (m *Manager) Start(sess *profilemgr.Session, accountEmail string, req ImportRequest, upload PSTUpload) (JobSnapshot, error) {
	if sess == nil || sess.DB == nil {
		return JobSnapshot{}, apperr.New(apperr.CodeInternal, "当前工作空间尚未就绪")
	}
	if len(req.Paths) == 0 {
		return JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "请先选择要导入的 .eml / .mbox / .pst 文件或文件夹")
	}

	m.mu.Lock()
	if m.current.Status == StatusScanning || m.current.Status == StatusRunning {
		m.mu.Unlock()
		return JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "当前已有正在进行的邮件导入任务，请等待完成或先停止")
	}
	jobID := fmt.Sprintf("imp-%d-%d", time.Now().UnixNano(), importJobSeq.Add(1))
	ctx, cancel := context.WithCancel(sess.Ctx)
	done := make(chan struct{})
	m.cancel = cancel
	m.done = done
	m.current = JobSnapshot{
		JobID:        jobID,
		Status:       StatusScanning,
		AccountID:    req.AccountID,
		TargetFolder: AllowedTargetFolder(req.TargetFolder),
		StartedAtMs:  time.Now().UnixMilli(),
	}
	initial := cloneSnapshot(m.current)
	m.mu.Unlock()

	cfg := config.LoadProfileSettings(sess.ProfileDir)
	deps := RunDeps{
		UploadPST:       upload,
		DB:              sess.DB,
		Blobs:           sess.Blobs,
		AccountEmail:    accountEmail,
		PhishingEnabled: cfg.PhishingCheckEnabled,
		OnProgress: func(snap JobSnapshot) {
			m.updateAndEmit(snap)
		},
		OnBatchImported: func(accountID string, addedIDs []string) {
			if m.bus != nil && len(addedIDs) > 0 {
				counts, _ := search.GetScopedCounts(sess.DB, "")
				m.bus.Emit(events.MailDelta, events.MailDeltaPayload{
					AccountID:    accountID,
					AddedIDs:     addedIDs,
					FolderCounts: counts.Counts,
				})
			}
		},
	}

	go func() {
		defer close(done)
		defer cancel()
		defer func() {
			m.mu.Lock()
			if m.done == done {
				m.cancel = nil
				m.done = nil
			}
			m.mu.Unlock()
		}()
		RunImport(ctx, jobID, req, deps)
	}()

	return initial, nil
}

func (m *Manager) Cancel(jobID string) (JobSnapshot, error) {
	m.mu.Lock()
	if jobID != "" && m.current.JobID != jobID {
		snap := cloneSnapshot(m.current)
		m.mu.Unlock()
		return snap, nil
	}
	cancel := m.cancel
	snap := cloneSnapshot(m.current)
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return snap, nil
}

func (m *Manager) State() JobSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return cloneSnapshot(m.current)
}

func (m *Manager) Reset() JobSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current.Status == StatusScanning || m.current.Status == StatusRunning {
		return cloneSnapshot(m.current)
	}
	m.current = JobSnapshot{Status: StatusIdle}
	return cloneSnapshot(m.current)
}

func (m *Manager) updateAndEmit(snap JobSnapshot) {
	m.mu.Lock()
	m.current = cloneSnapshot(snap)
	m.mu.Unlock()
	if m.bus != nil {
		m.bus.Emit(events.MailImportProgress, snap)
	}
}

func cloneSnapshot(s JobSnapshot) JobSnapshot {
	if len(s.Failures) > 0 {
		copied := make([]FailedItem, len(s.Failures))
		copy(copied, s.Failures)
		s.Failures = copied
	}
	return s
}
