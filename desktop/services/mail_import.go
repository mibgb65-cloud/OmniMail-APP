package services

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailimport"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

func RegisterMailImportLifecycleHook(mgr *profilemgr.Manager, s *MailService) {
	if mgr == nil || s == nil || s.importer == nil {
		return
	}
	mgr.RegisterHook(s.importer)
}

func (s *MailService) PickMailImportFiles() (mailimport.ScanSummary, error) {
	if s.app == nil {
		return mailimport.ScanSummary{}, apperr.New(apperr.CodeInternal, "当前无法打开系统文件选择窗口")
	}
	dlg := s.app.Dialog.OpenFile().
		SetTitle("选择要导入的邮件文件（.eml/.mbox/.pst）").
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("邮件文件（*.eml;*.mbox;*.mbx;*.pst）", "*.eml;*.mbox;*.mbx;*.pst")
	if s.win != nil {
		dlg.AttachToWindow(s.win)
	}
	picked, err := dlg.PromptForMultipleSelection()
	if err != nil || len(picked) == 0 {
		return mailimport.ScanSummary{}, nil
	}
	return s.ScanMailImportSources(picked)
}

func (s *MailService) PickMailImportDirectory() (mailimport.ScanSummary, error) {
	if s.app == nil {
		return mailimport.ScanSummary{}, apperr.New(apperr.CodeInternal, "当前无法打开系统文件夹选择窗口")
	}
	dlg := s.app.Dialog.OpenFile().
		SetTitle("选择包含 .eml/.mbox/.pst 邮件的文件夹").
		CanChooseFiles(false).
		CanChooseDirectories(true)
	if s.win != nil {
		dlg.AttachToWindow(s.win)
	}
	picked, err := dlg.PromptForSingleSelection()
	if err != nil || strings.TrimSpace(picked) == "" {
		return mailimport.ScanSummary{}, nil
	}
	return s.ScanMailImportSources([]string{picked})
}

func (s *MailService) ScanMailImportSources(paths []string) (mailimport.ScanSummary, error) {
	if len(paths) == 0 {
		return mailimport.ScanSummary{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, summary, err := mailimport.ScanPaths(ctx, paths)
	if err != nil {
		return mailimport.ScanSummary{}, err
	}
	return summary, nil
}

func (s *MailService) StartMailImport(req mailimport.ImportRequest) (mailimport.JobSnapshot, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailimport.JobSnapshot{}, err
	}
	if s.importer == nil {
		s.importer = mailimport.NewManagerWithTokens(s.bus, s.tokenMgr)
	}
	accID := strings.TrimSpace(req.AccountID)
	if accID == "" {
		return mailimport.JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "请选择要导入的目标邮箱账户")
	}
	acc, err := accounts.GetByID(sess.DB, sess.Vault, accID)
	if err != nil {
		return mailimport.JobSnapshot{}, err
	}
	req.AccountID = acc.ID
	req.TargetFolder = mailimport.AllowedTargetFolder(strings.TrimSpace(req.TargetFolder))
	if err = mailfolders.CheckImportTarget(sess.DB, acc.ID, req.TargetFolder); err != nil {
		return mailimport.JobSnapshot{}, err
	}
	req.TagLabelName = strings.TrimSpace(req.TagLabelName)
	if len([]rune(req.TagLabelName)) > 30 {
		return mailimport.JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "导入标签名称不能超过 30 个字符")
	}
	if len(req.Paths) == 0 {
		return mailimport.JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "请先选择要导入的邮件文件或文件夹")
	}
	if req.UploadPST && (acc.Protocol != "imap" || accounts.IsLocalArchive(acc)) {
		return mailimport.JobSnapshot{}, apperr.New(apperr.CodeInvalidInput, "请选择 IMAP 邮箱账户上传 PST 文件")
	}
	return s.importer.Start(sess, acc.Email, req, func(ctx context.Context, account, job string, report func(syncer.PSTProgress)) error {
		return syncer.UploadPST(ctx, sess, s.tokenMgr, account, job, report)
	})
}

func (s *MailService) CancelMailImport(jobID string) (mailimport.JobSnapshot, error) {
	if s.importer == nil {
		return mailimport.JobSnapshot{Status: mailimport.StatusIdle}, nil
	}
	return s.importer.Cancel(strings.TrimSpace(jobID))
}

func (s *MailService) GetMailImportState() (mailimport.JobSnapshot, error) {
	if s.importer == nil {
		return mailimport.JobSnapshot{Status: mailimport.StatusIdle}, nil
	}
	return s.importer.State(), nil
}

func (s *MailService) ResetMailImportState() (mailimport.JobSnapshot, error) {
	if s.importer == nil {
		return mailimport.JobSnapshot{Status: mailimport.StatusIdle}, nil
	}
	return s.importer.Reset(), nil
}

func (s *MailService) ExportMailImportFailures() (string, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return "", err
	}
	if s.importer == nil {
		return "", apperr.New(apperr.CodeNotFound, "当前没有可导出的导入失败记录")
	}
	st := s.importer.State()
	if len(st.Failures) == 0 {
		return "", apperr.New(apperr.CodeNotFound, "当前没有可导出的导入失败记录")
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "OmniMail 批量邮件导入失败清单（%s）\r\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&sb, "总失败数：%d（以下列出前 %d 条）\r\n\r\n", st.FailedCount+st.UploadFailed, len(st.Failures))
	for i, f := range st.Failures {
		fmt.Fprintf(&sb, "%d. %s\r\n   原因：%s\r\n", i+1, f.Source, f.Reason)
	}
	fn := fmt.Sprintf("omnimail-import-failures-%s.txt", time.Now().Format("20060102-150405"))
	target := filepath.Join(sess.ProfileDir, "exports", fn)
	if s.app != nil {
		dlg := s.app.Dialog.SaveFile().SetMessage("导出导入失败清单").SetFilename(fn)
		if s.win != nil {
			dlg.AttachToWindow(s.win)
		}
		if picked, pErr := dlg.PromptForSingleSelection(); pErr == nil && strings.TrimSpace(picked) != "" {
			target = picked
		} else {
			return "", nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", err
	}
	return target, os.WriteFile(target, []byte(sb.String()), 0o600)
}
