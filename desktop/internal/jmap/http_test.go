package jmap

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"omnimail/internal/apperr"
)

func TestJMAPTLSCertificatePin(t *testing.T) {
	var base string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, fakeSession(base, true))
	}))
	defer srv.Close()
	base = srv.URL
	cfg := testConfig(base + "/session")
	wrongPin := sha256.Sum256([]byte("incorrect pin"))
	cfg.CertFingerprint = hex.EncodeToString(wrongPin[:])
	if _, err := Connect(t.Context(), cfg); apperr.CodeOf(err) != apperr.CodeCertUntrusted {
		t.Fatal("错误指纹未被拦截", err)
	}
	pin := sha256.Sum256(srv.Certificate().Raw)
	cfg.CertFingerprint = hex.EncodeToString(pin[:])
	c, err := Connect(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}

func TestAuthenticatedRedirectDoesNotForwardCredentials(t *testing.T) {
	var reached atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached.Store(true)
		w.WriteHeader(403)
	}))
	defer target.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/session", http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	if _, err := Connect(t.Context(), testConfig(source.URL+"/session")); err == nil || reached.Load() {
		t.Fatal("有凭据的 Session 请求不能跨来源重定向")
	}
}
