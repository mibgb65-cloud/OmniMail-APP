package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestResolveDroppedLocalFilesAndDropTargetKind(t *testing.T) {
	dir := t.TempDir()
	videoPath := filepath.Join(dir, "20261209_录屏演示.mp4")
	pdfPath := filepath.Join(dir, "OmniMail-议程.pdf")
	emptyPath := filepath.Join(dir, "empty.txt")
	subDir := filepath.Join(dir, "subfolder")

	if err := os.WriteFile(videoPath, make([]byte, 2048), 0o600); err != nil {
		t.Fatalf("write video: %v", err)
	}
	if err := os.WriteFile(pdfPath, []byte("%PDF-1.4"), 0o600); err != nil {
		t.Fatalf("write pdf: %v", err)
	}
	if err := os.WriteFile(emptyPath, nil, 0o600); err != nil {
		t.Fatalf("write empty: %v", err)
	}
	if err := os.Mkdir(subDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	got := resolveDroppedLocalFiles([]string{
		"",
		"   ",
		filepath.Join(dir, "non-existent.zip"),
		subDir,
		videoPath,
		videoPath, // 同一批次重复路径应去重
		pdfPath,
		emptyPath,
	})
	if len(got) != 3 {
		t.Fatalf("expected 3 valid dropped files, got %d: %+v", len(got), got)
	}
	if got[0].Name != "20261209_录屏演示.mp4" || got[0].MimeType != "video/mp4" || got[0].SizeBytes != 2048 {
		t.Fatalf("unexpected video metadata: %+v", got[0])
	}
	if got[1].Name != "OmniMail-议程.pdf" || got[1].MimeType != "application/pdf" {
		t.Fatalf("unexpected pdf metadata: %+v", got[1])
	}
	if got[2].Name != "empty.txt" || got[2].SizeBytes != 0 || got[2].SizeText != "0 B" {
		t.Fatalf("unexpected empty file metadata: %+v", got[2])
	}

	if kind := resolveDropTargetKind(nil); kind != "" {
		t.Fatalf("nil details should return empty target, got %q", kind)
	}
	details := &application.DropTargetDetails{
		Attributes: map[string]string{"data-file-drop-target": " compose "},
	}
	if kind := resolveDropTargetKind(details); kind != "compose" {
		t.Fatalf("expected target 'compose', got %q", kind)
	}

	recordNativeFileDropShift(true)
	if !consumeNativeFileDropShift() {
		t.Fatal("expected first consumeNativeFileDropShift to return true")
	}
	if consumeNativeFileDropShift() {
		t.Fatal("expectedconsumeNativeFileDropShift to reset to false")
	}
}
