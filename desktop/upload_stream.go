package main

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/agentupload"
	"omnimail/internal/profilemgr"
)

const uploadImagePath = "/omnimail-upload/"

func serveUploadImage(w http.ResponseWriter, r *http.Request, mgr *profilemgr.Manager) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if mgr == nil {
		http.Error(w, "profile not active", http.StatusForbidden)
		return
	}
	sess, err := mgr.ActiveSession()
	if err != nil || sess == nil {
		http.Error(w, "profile locked", http.StatusForbidden)
		return
	}
	rawID := strings.TrimPrefix(r.URL.Path, uploadImagePath)
	id, _ := url.PathUnescape(strings.TrimSpace(rawID))
	if !isUploadImageID(id) {
		http.Error(w, "invalid upload id", http.StatusBadRequest)
		return
	}
	var name, mime, sha string
	var size int64
	if err := sess.DB.QueryRow(`SELECT name,size,mime,sha256 FROM omni_uploads WHERE id=?`, id).Scan(&name, &size, &mime, &sha); err != nil ||
		!strings.HasPrefix(mime, "image/") || len(sha) != 64 || size < 0 || size > agentupload.MaxBytes {
		http.Error(w, "upload not found", http.StatusNotFound)
		return
	}
	setUploadImageHeaders(w, sha)
	if mime == "image/tiff" || mime == "image/tif" {
		img, err := agentupload.ReadImage(r.Context(), sess.ProfileDir, id, sha)
		if err != nil {
			http.Error(w, "upload unreadable", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", img.MimeType)
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(img.Data))
		return
	}
	root, err := os.OpenRoot(filepath.Join(sess.ProfileDir, agentupload.DirName))
	if err != nil {
		http.Error(w, "upload store missing", http.StatusNotFound)
		return
	}
	defer root.Close()
	f, err := root.Open(id)
	if err != nil {
		http.Error(w, "upload missing", http.StatusNotFound)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() != size {
		http.Error(w, "upload invalid", http.StatusNotFound)
		return
	}
	version, err := agentupload.FileVersion(r.Context(), f)
	if err != nil || version != sha {
		http.Error(w, "upload changed", http.StatusNotFound)
		return
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "upload unreadable", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", mime)
	http.ServeContent(w, r, name, st.ModTime(), f)
}

func setUploadImageHeaders(w http.ResponseWriter, sha string) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Header().Set("ETag", `"`+sha+`"`)
}

func isUploadImageID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, ch := range id {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return false
		}
	}
	return true
}
