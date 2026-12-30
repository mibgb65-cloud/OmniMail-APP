package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/agentupload"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

func (s *AgentService) PickOmniUploads() ([]OmniUploadDTO, error) {
	return s.pickOmniUploads("选择要发给智能体的文件", false)
}

func (s *AgentService) PickOmniImages() ([]OmniUploadDTO, error) {
	return s.pickOmniUploads("选择要发给智能体的图片", true)
}

func (s *AgentService) pickOmniUploads(title string, imagesOnly bool) ([]OmniUploadDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	if s.app == nil {
		return nil, apperr.New(apperr.CodeInternal, "当前无法打开系统文件选择窗口")
	}
	dlg := s.app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(true).
		CanChooseDirectories(false)
	if imagesOnly {
		dlg = dlg.AddFilter("图片文件（*.png;*.jpg;*.jpeg;*.gif;*.webp;*.bmp;*.tif;*.tiff）", "*.png;*.jpg;*.jpeg;*.gif;*.webp;*.bmp;*.tif;*.tiff")
	}
	if s.win != nil {
		dlg.AttachToWindow(s.win)
	}
	paths, err := dlg.PromptForMultipleSelection()
	if err != nil || len(paths) == 0 {
		return []OmniUploadDTO{}, nil
	}
	return stageOmniUploads(sess, paths)
}

func (s *AgentService) StageOmniUploads(paths []string) ([]OmniUploadDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return stageOmniUploads(sess, paths)
}

func stageOmniUploads(sess *profilemgr.Session, paths []string) ([]OmniUploadDTO, error) {
	if len(paths) == 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "请选择要上传的文件")
	}
	if len(paths) > agentupload.MaxFiles {
		return nil, apperr.New(apperr.CodeInvalidInput, fmt.Sprintf("单次最多选择 %d 个文件", agentupload.MaxFiles))
	}
	dir := filepath.Join(sess.ProfileDir, agentupload.DirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	ctx := context.Background()
	out := make([]OmniUploadDTO, 0, len(paths))
	created := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for _, raw := range paths {
		clean := filepath.Clean(strings.TrimSpace(raw))
		if strings.TrimSpace(raw) == "" || len(clean) > 4096 || !filepath.IsAbs(clean) || strings.ContainsRune(clean, 0) {
			removeStagedUploads(sess, dir, created)
			return nil, apperr.New(apperr.CodeInvalidInput, "文件路径无效")
		}
		if seen[clean] {
			continue
		}
		seen[clean] = true
		item, id, err := stageOneUpload(ctx, sess, dir, clean)
		if err != nil {
			removeStagedUploads(sess, dir, created)
			return nil, err
		}
		created = append(created, id)
		out = append(out, item)
	}
	return out, nil
}

func stageOneUpload(ctx context.Context, sess *profilemgr.Session, dir, path string) (OmniUploadDTO, string, error) {
	var dto OmniUploadDTO
	src, err := os.Open(path)
	if err != nil {
		return dto, "", apperr.New(apperr.CodeInvalidInput, "无法读取文件："+filepath.Base(path))
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return dto, "", apperr.New(apperr.CodeInvalidInput, "请选择普通文件")
	}
	name := filepath.Base(path)
	if strings.TrimSpace(name) == "" || !config.ValidAiText(name, 160) {
		return dto, "", apperr.New(apperr.CodeInvalidInput, "文件名无效")
	}
	mimeType, isImage, ok := agentupload.Mime(name)
	if !ok {
		return dto, "", apperr.New(apperr.CodeInvalidInput, "不支持的文件格式："+name)
	}
	if info.Size() < 0 || info.Size() > agentupload.MaxBytes {
		return dto, "", apperr.New(apperr.CodeInvalidInput, "文件过大，单个文件最多 20 MB")
	}
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return dto, "", err
	}
	id := hex.EncodeToString(idBytes)
	tmp, err := os.CreateTemp(dir, ".upload-*.tmp")
	if err != nil {
		return dto, "", err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	hasher := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(src, agentupload.MaxBytes+1))
	if copyErr != nil || written != info.Size() || written > agentupload.MaxBytes {
		cleanup()
		if copyErr != nil {
			return dto, "", copyErr
		}
		return dto, "", apperr.New(apperr.CodeInvalidInput, "文件在读取期间发生变化，请重试")
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return dto, "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return dto, "", err
	}
	target := filepath.Join(dir, id)
	if err := os.Rename(tmpPath, target); err != nil {
		_ = os.Remove(tmpPath)
		return dto, "", err
	}
	_, err = sess.DB.ExecContext(ctx, `INSERT INTO omni_uploads(id,name,size,mime,sha256,created_at) VALUES(?,?,?,?,?,?)`,
		id, name, written, mimeType, hex.EncodeToString(hasher.Sum(nil)), time.Now().UnixMilli())
	if err != nil {
		_ = os.Remove(target)
		return dto, "", err
	}
	return OmniUploadDTO{ID: id, Name: name, SizeBytes: written, SizeText: formatUploadSize(written), MimeType: mimeType, IsImage: isImage}, id, nil
}
