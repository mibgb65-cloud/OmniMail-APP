package main

import (
	"database/sql"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

const maxRemoteImageStreamBytes = 25 << 20

func serveControlledRemoteImage(w http.ResponseWriter, r *http.Request, mgr *profilemgr.Manager) {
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
	mailID, targetURL, ok := security.ParseProxiedRemoteImagePath(r.URL.Path)
	if !ok {
		http.Error(w, "invalid remote image path", http.StatusBadRequest)
		return
	}
	parsedTarget, err := url.Parse(targetURL)
	if err != nil || security.ValidateRemoteImageTarget(parsedTarget) != nil {
		http.Error(w, "blocked remote image target", http.StatusForbidden)
		return
	}

	var accountID, sanitizedHTML, secLevel string
	var msgAllowed bool
	err = sess.DB.QueryRow(`SELECT account_id, body_html_sanitized, remote_images_allowed,
		CASE WHEN json_valid(security_json) THEN COALESCE(json_extract(security_json,'$.level'),'') ELSE '' END
		FROM messages WHERE id=?`, mailID).Scan(&accountID, &sanitizedHTML, &msgAllowed, &secLevel)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "message not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "query failed", http.StatusInternalServerError)
		return
	}
	settings, _ := mgr.GetAppSettings()
	if secLevel == "danger" || (settings.BlockRemoteImages && !msgAllowed) ||
		!security.ContainsSanitizedRemoteImage(sanitizedHTML, targetURL) {
		http.Error(w, "remote image blocked by policy", http.StatusForbidden)
		return
	}

	reqCtx, err := accounts.ContextWithProxy(r.Context(), sess.DB, accountID)
	if err != nil {
		http.Error(w, "account proxy unavailable", http.StatusBadGateway)
		return
	}
	if p, pErr := accounts.LoadProxyRuntime(sess.DB, sess.Vault, accountID); pErr == nil && p.HasOverride() {
		reqCtx = sysproxy.WithAccountProxy(reqCtx, p)
	}

	client := sysproxy.NewRemoteImageHTTPClient(reqCtx, 20*time.Second, security.CheckPublicRemoteImageIP)
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		if err := security.ValidateRemoteImageTarget(next.URL); err != nil {
			return err
		}
		next.Header.Del("Referer")
		next.Header.Del("Cookie")
		next.Header.Del("Authorization")
		next.Header.Del("Origin")
		return nil
	}

	upReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, parsedTarget.String(), nil)
	if err != nil {
		http.Error(w, "invalid upstream request", http.StatusBadRequest)
		return
	}
	upReq.Header.Set("Accept", "image/avif,image/webp,image/apng,image/png,image/jpeg,image/gif,*/*;q=0.5")
	upReq.Header.Set("User-Agent", "Mozilla/5.0 OmniMailImageProxy/1.0")

	resp, err := client.Do(upReq)
	if err != nil {
		if apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
			http.Error(w, "account proxy unreachable", http.StatusBadGateway)
			return
		}
		http.Error(w, "upstream image fetch failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "upstream non-200 status", http.StatusBadGateway)
		return
	}

	limited := io.LimitReader(resp.Body, maxRemoteImageStreamBytes)
	head := make([]byte, 512)
	n, readErr := io.ReadFull(limited, head)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		http.Error(w, "upstream read failed", http.StatusBadGateway)
		return
	}
	head = head[:n]
	safeType, ok := resolveSafeRasterImageContentType(resp.Header.Get("Content-Type"), head)
	if !ok {
		http.Error(w, "unsupported or unsafe image content type", http.StatusUnsupportedMediaType)
		return
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Type", safeType)
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	if len(head) > 0 {
		_, _ = w.Write(head)
	}
	_, _ = io.Copy(w, limited)
}

func resolveSafeRasterImageContentType(declared string, sample []byte) (string, bool) {
	sniffed := strings.ToLower(strings.TrimSpace(http.DetectContentType(sample)))
	if strings.Contains(sniffed, "html") || strings.Contains(sniffed, "xml") || strings.Contains(sniffed, "script") {
		return "", false
	}
	sampleTrim := strings.ToLower(strings.TrimSpace(string(sample)))
	if strings.HasPrefix(sampleTrim, "<svg") || strings.HasPrefix(sampleTrim, "<?xml") || strings.Contains(sampleTrim, "<svg") {
		return "", false
	}
	mediaType, _, _ := mime.ParseMediaType(strings.TrimSpace(declared))
	mediaType = strings.ToLower(mediaType)
	if strings.Contains(mediaType, "svg") || strings.Contains(mediaType, "html") || strings.Contains(mediaType, "xml") {
		return "", false
	}
	switch mediaType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "image/bmp", "image/x-icon", "image/vnd.microsoft.icon":
		return mediaType, true
	case "image/jpg":
		return "image/jpeg", true
	}
	if strings.HasPrefix(sniffed, "image/") && !strings.Contains(sniffed, "svg") {
		return sniffed, true
	}
	return "", false
}
