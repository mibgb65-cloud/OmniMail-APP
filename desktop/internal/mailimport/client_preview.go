package mailimport

import (
	"context"
	"slices"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

type clientPreview struct {
	id      string
	owner   *profilemgr.Session
	roots   []clients.Root
	catalog *clients.Catalog
}

func stalePreview() error {
	return apperr.New(apperr.CodeInvalidInput, "邮件来源已更新，请重新扫描")
}

func (m *Manager) hasPreview(sess *profilemgr.Session, id string) bool {
	return m.preview != nil && m.preview.owner == sess && m.preview.id == id && m.preview.catalog != nil
}

func (m *Manager) DiscoverClients(ctx context.Context, sess *profilemgr.Session, previous string, roots []clients.Root) (clients.Preview, error) {
	m.mu.Lock()
	if sess == nil || sess.Ctx.Err() != nil || (m.sess != nil && m.sess != sess) {
		m.mu.Unlock()
		return clients.Preview{}, stalePreview()
	}
	m.sess = sess
	if previous != "" {
		if m.preview == nil || m.preview.owner != sess || m.preview.id != previous {
			m.mu.Unlock()
			return clients.Preview{}, stalePreview()
		}
		all := slices.Clone(m.preview.roots)
		known := make(map[clients.Root]bool, len(all))
		for _, root := range all {
			known[root] = true
		}
		for _, root := range roots {
			if !known[root] {
				known[root] = true
				all = append(all, root)
			}
		}
		roots = all
	}
	m.scanSeq++
	seq := m.scanSeq
	m.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	catalog, err := clients.Scan(ctx, roots)
	if err != nil {
		return clients.Preview{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if seq != m.scanSeq || sess.Ctx.Err() != nil || ctx.Err() != nil || (m.sess != nil && m.sess != sess) {
		return clients.Preview{}, stalePreview()
	}
	m.preview = &clientPreview{id: catalog.Preview.ID, owner: sess, roots: roots, catalog: catalog}
	// 回收大型文件清单，保留少量来源信息，用户长时间停留后仍可一次启动。
	id := catalog.Preview.ID
	time.AfterFunc(30*time.Minute, func() { m.releaseClientFiles(id) })
	return catalog.Preview, nil
}

func (m *Manager) releaseClientFiles(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.preview != nil && m.preview.id == id && m.preview.catalog != nil {
		m.preview.catalog = &clients.Catalog{Preview: m.preview.catalog.Preview}
	}
}

func reloadClientFiles(ctx context.Context, roots []clients.Root, preview clients.Preview, selected []ClientSelection) (*clients.Catalog, error) {
	allowed := make(map[string]bool, len(preview.Sources))
	for _, source := range preview.Sources {
		allowed[source.ID] = true
	}
	for _, row := range selected {
		if !allowed[row.SourceID] {
			return nil, stalePreview()
		}
	}
	// 来源标识绑定客户端、规范化路径与账户地址。仅恢复本次选择的原有标识。
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	catalog, err := clients.Scan(ctx, roots)
	if err != nil {
		return nil, err
	}
	for _, row := range selected {
		if len(catalog.Files[row.SourceID]) == 0 {
			return nil, stalePreview()
		}
	}
	return catalog, nil
}

type ClientSelection struct {
	SourceID  string `json:"sourceId"`
	AccountID string `json:"accountId"`
	Automatic bool   `json:"automatic,omitempty"`
}

type ClientRequest struct {
	PreviewID  string            `json:"previewId"`
	Selections []ClientSelection `json:"selections"`
}

func (m *Manager) StartClients(sess *profilemgr.Session, req ClientRequest) (JobSnapshot, error) {
	m.mu.Lock()
	if req.PreviewID == "" || !m.hasPreview(sess, req.PreviewID) {
		m.mu.Unlock()
		return JobSnapshot{}, stalePreview()
	}
	catalog, roots := m.preview.catalog, m.preview.roots
	m.mu.Unlock()
	if len(req.Selections) == 0 || len(req.Selections) > len(catalog.Preview.Sources) {
		return JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "请选择要导入的邮件来源")
	}
	if catalog.Files == nil {
		var err error
		catalog, err = reloadClientFiles(sess.Ctx, roots, catalog.Preview, req.Selections)
		if err != nil {
			return JobSnapshot{}, err
		}
	}
	targets, err := clientTargets(sess, catalog, req.Selections)
	if err != nil {
		return JobSnapshot{}, err
	}
	initial := JobSnapshot{TargetFolder: "inbox"}
	var batch []clientPart
	for _, source := range catalog.Preview.Sources {
		target, ok := targets[source.ID]
		if !ok {
			continue
		}
		initial.TotalFiles += source.TotalFiles
		initial.TotalBytes += source.TotalBytes
		initial.Sources = append(initial.Sources, SourceProgress{
			Client: source.Client, Name: source.Name, AccountID: target.id, Status: StatusIdle, ArchiveName: target.archive,
		})
		batch = append(batch, clientPart{files: catalog.Files[source.ID], owner: source.Email,
			email: target.email, bytes: source.TotalBytes, connectedIMAP: target.connectedIMAP})
	}
	initial.AccountID = initial.Sources[0].AccountID
	return m.startJob(sess, initial, req.PreviewID, func(ctx context.Context, job JobSnapshot, deps RunDeps) {
		deps.openOriginals = func(ctx context.Context, account, email string) *syncer.ImportReader {
			return syncer.OpenImportReader(ctx, sess, m.tokens, account, email)
		}
		runClients(ctx, job, batch, deps)
	})
}
