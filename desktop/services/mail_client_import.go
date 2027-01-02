package services

import (
	"context"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport"
	"omnimail/internal/mailimport/clients"
)

// DiscoverMailClients 的新路径只来自系统目录或原生选择器。取消选择时保留原有预览。
func (s *MailService) DiscoverMailClients(ctx context.Context, mode, previous string) (clients.Preview, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return clients.Preview{}, err
	}
	var roots []clients.Root
	switch mode {
	case "auto":
		if previous == "" {
			roots = clients.DefaultRoots()
		}
	case "folder", "files":
		if s.app == nil {
			return clients.Preview{}, apperr.New(apperr.CodeInternal, "无法打开系统选择窗口")
		}
		files := mode == "files"
		dlg := s.app.Dialog.OpenFile().CanChooseDirectories(!files).CanChooseFiles(files)
		if s.win != nil {
			dlg.AttachToWindow(s.win)
		}
		if files {
			dlg.SetTitle("添加邮件文件").AddFilter("邮件文件", "*.eml;*.emlx;*.mbox;*.mbx;*.pst;*.ost;*.fox;*.box")
		} else {
			dlg.SetTitle("添加邮件客户端数据目录或导出文件夹")
		}
		paths, err := dlg.PromptForMultipleSelection()
		if err != nil {
			return clients.Preview{}, apperr.New(apperr.CodeInternal, "无法读取选择的邮件来源")
		}
		for _, path := range paths {
			if path != "" {
				roots = append(roots, clients.Root{Path: path})
			}
		}
		if len(roots) == 0 {
			return clients.Preview{}, nil
		}
	default:
		return clients.Preview{}, apperr.New(apperr.CodeInvalidInput, "请选择有效的邮件来源")
	}
	return s.importer.DiscoverClients(ctx, sess, previous, roots)
}

func (s *MailService) StartClientMailImport(req mailimport.ClientRequest) (mailimport.JobSnapshot, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mailimport.JobSnapshot{}, err
	}
	return s.importer.StartClients(sess, req)
}
