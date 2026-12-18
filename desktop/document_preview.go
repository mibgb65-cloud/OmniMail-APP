package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"omnimail/internal/documentread"
	"omnimail/internal/profilemgr"
)

const documentPreviewPath = "/omnimail-preview/"

// 预览只接受当前空间内的附件记录 ID。与正文内嵌图分开，禁止按 CID 或草稿 ID 回退。
func serveDocumentPreview(w http.ResponseWriter, r *http.Request, mgr *profilemgr.Manager) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, documentPreviewPath)
	if len(id) == 0 || len(id) > 256 || id == "." || id == ".." || strings.ContainsAny(id, "/\\\x00\r\n") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if mgr == nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	sess, err := mgr.ActiveSession()
	if err != nil || sess == nil || sess.Meta.ID == "" || r.URL.Query().Get("profile") != sess.Meta.ID {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	var sha, name string
	err = sess.DB.QueryRowContext(ctx, `SELECT blob_sha256,filename FROM attachments WHERE id=? AND status='ready'`, id).Scan(&sha, &name)
	if err != nil || sha == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	filePath, err := sess.Blobs.AttachmentPath(sha)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	file, err := os.Open(filePath)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	preview, err := documentread.ReadPreview(ctx, name, file, info.Size())
	switch {
	case ctx.Err() != nil || sess.Ctx.Err() != nil:
		w.WriteHeader(http.StatusRequestTimeout)
	case errors.Is(err, documentread.ErrUnsupported):
		w.WriteHeader(http.StatusUnsupportedMediaType)
	case errors.Is(err, documentread.ErrPreviewLimit):
		w.WriteHeader(http.StatusRequestEntityTooLarge)
	case err != nil:
		w.WriteHeader(http.StatusUnprocessableEntity)
	default:
		_, _ = sess.DB.ExecContext(ctx, `UPDATE attachments SET last_access_at=? WHERE id=?`, time.Now().UnixMilli(), id)
		if preview.Kind == "pdf" {
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", "attachment")
			_, _ = io.CopyN(w, file, info.Size())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(preview)
	}
}
