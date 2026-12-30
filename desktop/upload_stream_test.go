package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/tiff"

	"omnimail/internal/agentupload"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestUploadImageStreamServesValidatedImageOnly(t *testing.T) {
	root := t.TempDir()
	store := &DesktopStateStore{configRoot: filepath.Join(root, "cfg"), localRoot: filepath.Join(root, "local"), installDir: filepath.Join(root, "app")}
	svc := NewDesktopService(store, LaunchIntent{})
	if _, err := svc.CompleteInitialSetup(InitialSetupInput{DataDir: filepath.Join(root, "data"), Preferences: DesktopPreferences{ThemePreference: "system", ResolvedTheme: "light", Language: "zh-CN"}}); err != nil {
		t.Fatal(err)
	}
	mgr := profilemgr.NewManager(store, events.NewBus())
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(sess.ProfileDir, agentupload.DirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	seed := func(id, name, mime string, data []byte) string {
		t.Helper()
		sum := sha256.Sum256(data)
		sha := hex.EncodeToString(sum[:])
		if err := os.WriteFile(filepath.Join(dir, id), data, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := sess.DB.Exec(`INSERT INTO omni_uploads(id,name,size,mime,sha256,created_at) VALUES(?,?,?,?,?,?)`,
			id, name, len(data), mime, sha, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		return sha
	}
	handler := wrapAssetHandler(http.NotFoundHandler(), mgr)
	serve := func(method, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		return rec
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	pngData := pngBuf.Bytes()
	pngID := strings.Repeat("a", 32)
	pngSHA := seed(pngID, "现场截图.png", "image/png", pngData)

	rec := serve(http.MethodGet, uploadImagePath+pngID)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), pngData) {
		t.Fatalf("原图返回异常: status=%d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("ETag"); got != `"`+pngSHA+`"` {
		t.Fatalf("ETag = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatal("缺少安全响应头")
	}
	if head := serve(http.MethodHead, uploadImagePath+pngID); head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD 返回异常: status=%d len=%d", head.Code, head.Body.Len())
	}
	if post := serve(http.MethodPost, uploadImagePath+pngID); post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST 应被拒绝: status=%d", post.Code)
	}

	for _, path := range []string{
		uploadImagePath,
		uploadImagePath + "not-hex",
		uploadImagePath + strings.Repeat("A", 32),
		uploadImagePath + pngID + "%2F..",
	} {
		if rec := serve(http.MethodGet, path); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s 应返回 400，实际 %d", path, rec.Code)
		}
	}
	missingID := strings.Repeat("f", 32)
	if rec := serve(http.MethodGet, uploadImagePath+missingID); rec.Code != http.StatusNotFound {
		t.Fatalf("不存在上传应 404，实际 %d", rec.Code)
	}
	docData := []byte("not an image")
	docID := strings.Repeat("c", 32)
	seed(docID, "说明.txt", "text/plain", docData)
	if rec := serve(http.MethodGet, uploadImagePath+docID); rec.Code != http.StatusNotFound || bytes.Contains(rec.Body.Bytes(), docData) {
		t.Fatalf("非图片上传不应返回内容: status=%d", rec.Code)
	}

	var tiffBuf bytes.Buffer
	if err := tiff.Encode(&tiffBuf, image.NewRGBA(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatal(err)
	}
	tiffID := strings.Repeat("b", 32)
	seed(tiffID, "扫描件.tiff", "image/tiff", tiffBuf.Bytes())
	rec = serve(http.MethodGet, uploadImagePath+tiffID)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/") || !bytes.HasPrefix(rec.Body.Bytes(), []byte("\x89PNG\r\n\x1a\n")) || bytes.Equal(rec.Body.Bytes(), tiffBuf.Bytes()) {
		t.Fatalf("TIFF 应转为浏览器可显示图片: status=%d type=%q", rec.Code, rec.Header().Get("Content-Type"))
	}

	tamperID := strings.Repeat("e", 32)
	tampered := []byte("same-size-tampered-image-bytes")
	tamperedNext := []byte("same-size-tampered-image-BYTES")
	seed(tamperID, "tamper.png", "image/png", tampered)
	if err := os.WriteFile(filepath.Join(dir, tamperID), tamperedNext, 0o600); err != nil {
		t.Fatal(err)
	}
	if rec := serve(http.MethodGet, uploadImagePath+tamperID); rec.Code != http.StatusNotFound || bytes.Contains(rec.Body.Bytes(), tamperedNext) {
		t.Fatalf("文件版本变化后不应返回内容: status=%d", rec.Code)
	}

	goneID := strings.Repeat("d", 32)
	sum := sha256.Sum256([]byte("gone"))
	if _, err := sess.DB.Exec(`INSERT INTO omni_uploads(id,name,size,mime,sha256,created_at) VALUES(?,?,?,?,?,?)`,
		goneID, "missing.png", 4, "image/png", hex.EncodeToString(sum[:]), time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if rec := serve(http.MethodGet, uploadImagePath+goneID); rec.Code != http.StatusNotFound {
		t.Fatalf("缺失文件应 404，实际 %d", rec.Code)
	}
}
