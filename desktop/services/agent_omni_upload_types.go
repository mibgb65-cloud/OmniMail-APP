package services

import (
	"fmt"
	"os"
	"path/filepath"

	"omnimail/internal/profilemgr"
)

type OmniUploadDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
	SizeText  string `json:"sizeText"`
	MimeType  string `json:"mimeType"`
	IsImage   bool   `json:"isImage"`
}

func removeStagedUploads(sess *profilemgr.Session, dir string, ids []string) {
	for _, id := range ids {
		_ = os.Remove(filepath.Join(dir, id))
		_, _ = sess.DB.Exec(`DELETE FROM omni_uploads WHERE id=?`, id)
	}
}

func formatUploadSize(size int64) string {
	if size >= 1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	}
	if size >= 1024 {
		return fmt.Sprintf("%d KB", (size+512)/1024)
	}
	return fmt.Sprintf("%d B", size)
}
