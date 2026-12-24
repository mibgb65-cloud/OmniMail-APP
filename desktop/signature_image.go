package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

const signatureImagePath = "/omnimail-signature-image"

// 只在发起请求的工作空间内写入原图。自定义请求头也阻止跨站表单直接提交文件。
func serveSignatureImage(w http.ResponseWriter, r *http.Request, mgr *profilemgr.Manager) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	profile := r.Header.Get("X-OmniMail-Profile")
	if mgr == nil || profile == "" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	sess, err := mgr.ActiveSession()
	if err != nil || sess == nil || sess.Meta.ID != profile {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	const limit = outbox.MaxInlineImageBytes
	if r.ContentLength > limit {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil || len(data) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(data) > limit {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	if sess.Ctx.Err() != nil || r.Context().Err() != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	img, err := outbox.SaveSignatureImage(sess, data)
	switch {
	case errors.Is(err, outbox.ErrInvalidSignatureImage):
		w.WriteHeader(http.StatusUnsupportedMediaType)
	case err != nil:
		w.WriteHeader(http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(img)
	}
}
