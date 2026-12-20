package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/contacts"
)

func (s *ContactService) ExportVCard(contactIDs []string) (string, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return "", err
	}
	content, err := contacts.ExportVCardContent(sess.DB, contactIDs)
	if err != nil {
		return "", err
	}
	defaultName := fmt.Sprintf("contacts-%s.vcf", time.Now().Format("20060102"))
	target, err := s.selectExportTarget(defaultName)
	if err != nil {
		return "", err
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return "", nil
	}
	if err := writeExportFile(target, []byte(content)); err != nil {
		return "", err
	}
	return target, nil
}

// selectExportTarget 只接受用户明确选择的位置；取消、无窗口或无目标均不写文件也不报成功。
func (s *ContactService) selectExportTarget(defaultName string) (string, error) {
	var target string
	var err error
	switch {
	case s.exportTarget != nil:
		target, err = s.exportTarget(defaultName)
	case s.app == nil:
		return "", nil
	default:
		dlg := s.app.Dialog.SaveFile().SetFilename(defaultName).AddFilter("vCard 文件", "*.vcf")
		if s.win != nil {
			dlg.AttachToWindow(s.win)
		}
		target, err = dlg.PromptForSingleSelection()
	}
	if err != nil {
		if isDialogCancelled(err) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(target), nil
}

func isDialogCancelled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "cancel")
}

// writeExportFile 先写同目录临时文件再替换目标，写入失败时不会截断已有文件。
func writeExportFile(target string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(target), ".omnimail-contacts-*.tmp")
	if err != nil {
		return err
	}
	tmp := file.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}
