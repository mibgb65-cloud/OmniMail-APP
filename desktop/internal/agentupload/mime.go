package agentupload

import (
	"mime"
	"path/filepath"
	"strings"

	"omnimail/internal/documentread"
)

func Mime(name string) (mimeType string, isImage, ok bool) {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png":
		return "image/png", true, true
	case ".jpg", ".jpeg":
		return "image/jpeg", true, true
	case ".gif":
		return "image/gif", true, true
	case ".webp":
		return "image/webp", true, true
	case ".bmp":
		return "image/bmp", true, true
	case ".tif", ".tiff":
		return "image/tiff", true, true
	}
	if !documentread.Supported(name) {
		return "", false, false
	}
	mimeType = strings.TrimSpace(strings.Split(mime.TypeByExtension(ext), ";")[0])
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	return mimeType, false, true
}
