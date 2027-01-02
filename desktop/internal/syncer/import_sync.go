package syncer

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

// 预览仅提供当前账号的可选目录，执行前再次核对邮件范围和目标。
type ImportSyncPlan struct {
	ID            string             `json:"id"`
	AccountID     string             `json:"accountId"`
	Email         string             `json:"email"`
	Total         int                `json:"total"`
	Folders       int                `json:"folders"`
	Matched       int                `json:"matched"`
	TextOnly      int                `json:"textOnly"`
	Incomplete    int                `json:"incomplete"`
	Missing       []string           `json:"missing"`
	Unavailable   []string           `json:"unavailable"`
	Targets       []ImportSyncFolder `json:"targets"`
	SuggestedID   string             `json:"suggestedId"`
	SuggestedName string             `json:"suggestedName"`
	Delimiter     string             `json:"delimiter"`
	destination   *ImportSyncTarget
	job, folder   string
	stamp         [32]byte
	expires       time.Time
}

var errPSTStore = apperr.New(apperr.CodeInternal, "无法更新邮件同步记录")
var errImportChanged = apperr.New(apperr.CodeInvalidInput, "邮件或文件夹已变动，请重新确认要同步的内容")

func PreviewImportSync(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, account, job, folder string) (ImportSyncPlan, error) {
	var plan ImportSyncPlan
	if account == "" || len(account) > 512 || len(job) > 160 || folder != "" && (job != "" || !mailfolders.IsCustom(folder)) {
		return plan, errImportChanged
	}
	err := withImportTransfer(ctx, sess, tm, account, func(t *pstTransfer) error {
		t.job, t.folder, t.allKinds = job, folder, true
		folders, err := t.folders(ctx)
		if err != nil {
			return errPSTStore
		}
		if len(folders) == 0 {
			return apperr.New(apperr.CodeInvalidInput, "此邮箱没有待同步的导入邮件或文件夹")
		}
		boxes, err := listIMAPFolders(ctx, t.cli)
		if err != nil {
			return apperr.New(apperr.CodeNetworkOffline, "无法读取邮箱文件夹，请检查网络后重试")
		}
		plan = t.plan(folders, boxes)
		plan.setTargets(folders, boxes)
		plan.ID = rand.Text()
		plan.expires = time.Now().Add(10 * time.Minute)
		return nil
	})
	return plan, err
}

func SyncImported(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, plan ImportSyncPlan, create bool, report func(PSTProgress)) error {
	if plan.ID == "" || time.Now().After(plan.expires) {
		return errImportChanged
	}
	return withImportTransfer(ctx, sess, tm, plan.AccountID, func(t *pstTransfer) error {
		t.job, t.folder, t.allKinds, t.approval, t.create, t.report = plan.job, plan.folder, true, &plan, create, report
		return t.run(ctx)
	})
}

func withImportTransfer(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, account string, run func(*pstTransfer) error) error {
	key := folderAccount{sess.DB, account}
	if _, busy := folderOperations.LoadOrStore(key, true); busy {
		return apperr.New(apperr.CodeInvalidInput, "此邮箱正在更新文件夹，请稍后重试")
	}
	defer folderOperations.Delete(key)
	cfg, acc, err := accounts.ResolveEndpointConfig(ctx, sess.DB, sess.Vault, tm, account)
	if err != nil || acc.Protocol != "imap" || accounts.IsLocalArchive(acc) {
		return apperr.New(apperr.CodeInvalidInput, "请检查邮箱的连接状态")
	}
	cli, err := dialIMAPIfActive(ctx, backfillIMAPDialer(ctx, cfg))
	if err != nil {
		return apperr.New(apperr.CodeNetworkOffline, "无法连接邮箱，请检查网络后重试")
	}
	defer cli.Close()
	t := pstTransfer{profileDir: sess.ProfileDir, db: sess.DB, blobs: sess.Blobs, cli: cli, account: account, email: acc.Email}
	t.endpoint = fmt.Sprintf("%q %v %q %q", cfg.ImapHost, cfg.ImapPort, cfg.ImapSecurity, cfg.Username)
	return run(&t)
}

func (t *pstTransfer) plan(folders []*pstFolder, boxes []mailproto.DiscoveredMailbox) ImportSyncPlan {
	plan := ImportSyncPlan{AccountID: t.account, Email: t.email, job: t.job, folder: t.folder, Folders: len(folders), Missing: []string{}, Unavailable: []string{}}
	seen := map[string]bool{}
	hash := sha256.New()
	fmt.Fprintf(hash, "%q %q %q %q %q\n", t.account, strings.ToLower(t.email), t.endpoint, t.job, t.folder)
	catalog := newImportCatalog(boxes)
	for _, f := range folders {
		f.remote, f.missing = catalog.match(f)
		fmt.Fprintf(hash, "%q %q %q %q\n", f.id, f.path, f.remote, f.missing)
		switch {
		case f.remote == "":
			plan.Unavailable = append(plan.Unavailable, f.path)
		case len(f.missing) == 0:
			plan.Matched += len(f.messages)
		default:
			for _, name := range f.missing {
				if !seen[name] {
					seen[name] = true
					plan.Missing = append(plan.Missing, name)
				}
			}
		}
		for _, m := range f.messages {
			fmt.Fprintf(hash, "%q %q %q %q %v %t %t %t %t\n", m.id, m.sha, m.rfc, m.pending, m.received, m.unread, m.starred, m.textOnly, m.incomplete)
			plan.Total++
			if m.textOnly {
				plan.TextOnly++
			}
			if m.incomplete {
				plan.Incomplete++
			}
		}
	}
	copy(plan.stamp[:], hash.Sum(nil))
	return plan
}

var ErrNeedsFolders = errors.New("请在导入结果中确认创建邮箱文件夹")
