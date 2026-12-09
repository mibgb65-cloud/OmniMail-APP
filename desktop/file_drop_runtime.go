package main

import (
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	wailsEvents "github.com/wailsapp/wails/v3/pkg/events"

	"omnimail/internal/events"
)

const dropTargetAttrName = "data-file-drop-target"

var (
	nativeFileDropShift atomic.Bool
	fallbackExtMimes    = map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".webp": "image/webp",
		".bmp":  "image/bmp",
		".avif": "image/avif",
		".pdf":  "application/pdf",
		".mp4":  "video/mp4",
		".zip":  "application/zip",
		".txt":  "text/plain",
	}
)

func recordNativeFileDropShift(shift bool) {
	nativeFileDropShift.Store(shift)
}

func consumeNativeFileDropShift() bool {
	return nativeFileDropShift.Swap(false)
}

func resolveDropTargetKind(details *application.DropTargetDetails) string {
	if details == nil || len(details.Attributes) == 0 {
		return ""
	}
	return strings.TrimSpace(details.Attributes[dropTargetAttrName])
}

func detectLocalFileMimeType(cleanPath string) string {
	ext := strings.ToLower(filepath.Ext(cleanPath))
	if ext != "" {
		if known, ok := fallbackExtMimes[ext]; ok {
			return known
		}
		if mt := strings.TrimSpace(strings.Split(mime.TypeByExtension(ext), ";")[0]); mt != "" {
			return mt
		}
	}
	return "application/octet-stream"
}

func resolveDroppedLocalFiles(paths []string) []events.DesktopDroppedFile {
	if len(paths) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(paths))
	out := make([]events.DesktopDroppedFile, 0, len(paths))
	for _, raw := range paths {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		clean := filepath.Clean(trimmed)
		if clean == "" || clean == "." {
			continue
		}
		if _, dup := seen[clean]; dup {
			continue
		}
		st, err := os.Stat(clean)
		if err != nil || st.IsDir() {
			continue
		}
		seen[clean] = struct{}{}
		sz := st.Size()
		out = append(out, events.DesktopDroppedFile{
			Path:      clean,
			Name:      filepath.Base(clean),
			SizeBytes: sz,
			SizeText:  formatHumanBytes(sz),
			MimeType:  detectLocalFileMimeType(clean),
		})
	}
	return out
}

func attachWindowFileDropBridge(win *application.WebviewWindow, bus *events.Bus) {
	if win == nil || bus == nil {
		return
	}
	win.OnWindowEvent(wailsEvents.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		shift := consumeNativeFileDropShift()
		if event == nil || event.Context() == nil {
			return
		}
		target := resolveDropTargetKind(event.Context().DropTargetDetails())
		if target == "" {
			return
		}
		files := resolveDroppedLocalFiles(event.Context().DroppedFiles())
		if len(files) == 0 {
			return
		}
		bus.Emit(events.DesktopFilesDropped, events.DesktopFilesDroppedPayload{
			Target:   target,
			ShiftKey: shift,
			Files:    files,
		})
	})
}
