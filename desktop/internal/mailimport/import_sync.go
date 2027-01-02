package mailimport

import (
	"context"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
)

type importSync struct {
	owner       *profilemgr.Session
	job, folder string
	plan        syncer.ImportSyncPlan
}

var errSyncPreview = apperr.New(apperr.CodeInvalidInput, "同步范围已更新，请重新确认")

func (m *Manager) PreviewSync(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, account, job, folder string) (syncer.ImportSyncPlan, error) {
	m.mu.Lock()
	if sess.Ctx.Err() != nil || m.sess != nil && m.sess != sess || m.current.Status == StatusScanning || m.current.Status == StatusRunning {
		m.mu.Unlock()
		return syncer.ImportSyncPlan{}, errSyncPreview
	}
	attempt := &importSync{owner: sess, job: job, folder: folder}
	m.syncPlan = attempt
	m.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	plan, err := syncer.PreviewImportSync(ctx, sess, tm, account, job, folder)
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		return syncer.ImportSyncPlan{}, err
	}
	if m.syncPlan != attempt || ctx.Err() != nil {
		return syncer.ImportSyncPlan{}, errSyncPreview
	}
	attempt.plan = plan
	return plan, nil
}

func (m *Manager) StartSync(sess *profilemgr.Session, tm *oauth.TokenManager, id string, create bool) (JobSnapshot, error) {
	return m.startSync(sess, tm, id, create, nil)
}

func (m *Manager) StartSyncTo(sess *profilemgr.Session, tm *oauth.TokenManager, id string, target syncer.ImportSyncTarget) (JobSnapshot, error) {
	return m.startSync(sess, tm, id, target.Create, &target)
}

func (m *Manager) startSync(sess *profilemgr.Session, tm *oauth.TokenManager, id string, create bool, target *syncer.ImportSyncTarget) (JobSnapshot, error) {
	m.mu.Lock()
	pending := m.syncPlan
	if id == "" || pending == nil || pending.owner != sess || pending.plan.ID != id {
		m.mu.Unlock()
		return JobSnapshot{}, errSyncPreview
	}
	m.syncPlan = nil
	m.mu.Unlock()
	plan := pending.plan
	initial := JobSnapshot{
		AccountID: plan.AccountID, TargetFolder: pending.folder, SyncOnly: true, SyncSourceJob: pending.job,
		UploadRequested: true, Uploading: true, UploadTotal: plan.Total,
	}
	if target != nil {
		path, err := plan.Choose(*target)
		if err != nil {
			return JobSnapshot{}, err
		}
		initial.SyncDestination = path
	}
	return m.startJob(sess, initial, "", func(ctx context.Context, job JobSnapshot, deps RunDeps) {
		job.Status = StatusRunning
		deps.UploadPST = func(ctx context.Context, _, _ string, report func(syncer.PSTProgress)) error {
			return syncer.SyncImported(ctx, sess, tm, plan, create, report)
		}
		uploadPST(ctx, &job, deps)
		status := StatusCompleted
		if ctx.Err() != nil {
			status = StatusCancelled
		} else if job.Status == StatusFailed || (job.UploadFailed > 0 && job.UploadedCount+job.AlreadyRemote+job.CloudFolders == 0) {
			status = StatusFailed
		}
		finalizeSnapshot(job, status, job.ErrorMessage, deps.OnProgress)
	})
}

func (m *Manager) importedDelta(sess *profilemgr.Session) func(string, []string) {
	return func(accountID string, addedIDs []string) {
		if m.bus != nil && len(addedIDs) > 0 {
			counts, _ := search.GetScopedCounts(sess.DB, "")
			m.bus.Emit(events.MailDelta, events.MailDeltaPayload{AccountID: accountID, AddedIDs: addedIDs, FolderCounts: counts.Counts})
		}
	}
}
