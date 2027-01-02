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
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

var importJobSeq atomic.Uint64

// Manager 协调当前工作空间的批量邮件导入任务（单活跃任务、支持取消、工作空间切换自动中止）。
type Manager struct {
	mu       sync.Mutex
	bus      *events.Bus
	tokens   *oauth.TokenManager
	sess     *profilemgr.Session
	cancel   context.CancelFunc
	done     chan struct{}
	current  JobSnapshot
	preview  *clientPreview
	scanSeq  uint64
	syncPlan *importSync
}

func NewManager(bus *events.Bus) *Manager {
	return NewManagerWithTokens(bus, nil)
}

func NewManagerWithTokens(bus *events.Bus, tokens *oauth.TokenManager) *Manager {
	return &Manager{bus: bus, tokens: tokens, current: JobSnapshot{Status: StatusIdle}}
}

func (m *Manager) OnSessionOpened(sess *profilemgr.Session) {
	m.mu.Lock()
	if m.sess == sess || sess.Ctx.Err() != nil {
		m.mu.Unlock()
		return
	}
	m.stopRunningUnlocked()
	m.sess = sess
	m.preview = nil
	m.syncPlan = nil
	m.current = JobSnapshot{Status: StatusIdle}
	m.mu.Unlock()
}

func (m *Manager) OnSessionClosing(sess *profilemgr.Session) {
	m.mu.Lock()
	var wait chan struct{}
	if sess != nil && m.sess == sess {
		wait = m.stopRunningUnlocked()
		m.sess = nil
		m.preview = nil
		m.syncPlan = nil
	}
	m.mu.Unlock()
	if wait != nil {
		<-wait
	}
	m.mu.Lock()
	if m.sess == nil {
		m.current = JobSnapshot{Status: StatusIdle}
	}
	m.mu.Unlock()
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
		return JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "请选择要导入的邮件文件或文件夹")
	}
	initial := JobSnapshot{AccountID: req.AccountID, TargetFolder: AllowedTargetFolder(req.TargetFolder)}
	return m.startJob(sess, initial, "", func(ctx context.Context, job JobSnapshot, deps RunDeps) {
		deps.AccountEmail, deps.UploadPST = accountEmail, upload
		RunImport(ctx, job.JobID, req, deps)
	})
}

func (m *Manager) startJob(sess *profilemgr.Session, initial JobSnapshot, previewID string, run func(context.Context, JobSnapshot, RunDeps)) (JobSnapshot, error) {
	m.mu.Lock()
	if sess.Ctx.Err() != nil || (m.sess != nil && m.sess != sess) || (previewID != "" && !m.hasPreview(sess, previewID)) {
		m.mu.Unlock()
		return JobSnapshot{}, stalePreview()
	}
	if m.current.Status == StatusScanning || m.current.Status == StatusRunning {
		m.mu.Unlock()
		return JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "当前已有正在进行的邮件导入任务，请等待完成或先停止")
	}
	jobID := fmt.Sprintf("imp-%d-%d", time.Now().UnixNano(), importJobSeq.Add(1))
	ctx, cancel := context.WithCancel(sess.Ctx)
	done := make(chan struct{})
	m.cancel = cancel
	m.done = done
	m.sess = sess
	m.syncPlan = nil
	if previewID != "" {
		m.preview.catalog = nil
	}
	m.scanSeq++
	initial.JobID, initial.Status, initial.StartedAtMs = jobID, StatusScanning, time.Now().UnixMilli()
	initial.ProfileID = sess.Meta.ID
	m.current = cloneSnapshot(initial)
	m.mu.Unlock()

	cfg := config.LoadProfileSettings(sess.ProfileDir)
	deps := RunDeps{
		DB:              sess.DB,
		Blobs:           sess.Blobs,
		PhishingEnabled: cfg.PhishingCheckEnabled,
		OnProgress: func(snap JobSnapshot) {
			snap.ProfileID = sess.Meta.ID
			m.updateAndEmit(snap)
		},
		OnBatchImported: m.importedDelta(sess),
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
		run(ctx, cloneSnapshot(initial), deps)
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
	m.syncPlan = nil
	return cloneSnapshot(m.current)
}

func (m *Manager) updateAndEmit(snap JobSnapshot) {
	m.mu.Lock()
	if m.sess == nil || m.current.JobID != snap.JobID {
		m.mu.Unlock()
		return
	}
	m.current = cloneSnapshot(snap)
	m.mu.Unlock()
	if m.bus != nil {
		m.bus.Emit(events.MailImportProgress, snap)
	}
}
