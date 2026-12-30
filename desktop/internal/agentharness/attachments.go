package agentharness

import (
	"fmt"
	"os"
	"path/filepath"
)

// Codex app-server 通过本地路径读取图片，渲染后的临时文件在本轮结束后立即清理。
func writeTurnImageFiles(profileDir string, images []ImageAttachment) ([]string, func(), error) {
	cleanup := func() {}
	if len(images) == 0 {
		return nil, cleanup, nil
	}
	if profileDir == "" {
		return nil, cleanup, ErrProtocolFailed
	}
	dir, err := os.MkdirTemp(profileDir, "agent-images-")
	if err != nil {
		return nil, cleanup, ErrProtocolFailed
	}
	cleanup = func() { _ = os.RemoveAll(dir) }
	paths := make([]string, 0, len(images))
	for i, image := range images {
		ext := ""
		switch image.MimeType {
		case "image/png":
			ext = ".png"
		case "image/jpeg":
			ext = ".jpg"
		default:
			cleanup()
			return nil, func() {}, ErrProtocolFailed
		}
		if len(image.Data) == 0 || len(image.Data) > 8<<20 {
			cleanup()
			return nil, func() {}, ErrProtocolFailed
		}
		path := filepath.Join(dir, fmt.Sprintf("image-%d%s", i+1, ext))
		if err := os.WriteFile(path, image.Data, 0o600); err != nil {
			cleanup()
			return nil, func() {}, ErrProtocolFailed
		}
		paths = append(paths, path)
	}
	return paths, cleanup, nil
}
