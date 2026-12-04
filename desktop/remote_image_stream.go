package main

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
	"omnimail/internal/sysproxy"
)

const (
	maxRemoteImageStreamBytes = 25 << 20
	remoteImageBrowserUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36"
)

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

	resp, err := fetchControlledRemoteImage(reqCtx, parsedTarget.String())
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
	declaredCT := resp.Header.Get("Content-Type")
	if safeType, ok := resolveSafeRasterImageContentType(declaredCT, head); ok {
		writeControlledImageHeaders(w, safeType, "default-src 'none'")
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		if len(head) > 0 {
			_, _ = w.Write(head)
		}
		_, _ = io.Copy(w, limited)
		return
	}
	if isLikelySVGPayload(declaredCT, head) {
		serveSanitizedRemoteSVG(w, r, head, limited)
		return
	}
	http.Error(w, "unsupported or unsafe image content type", http.StatusUnsupportedMediaType)
}

func fetchControlledRemoteImage(reqCtx context.Context, rawURL string) (*http.Response, error) {
	client := sysproxy.NewRemoteImageHTTPClient(reqCtx, 25*time.Second, security.CheckPublicRemoteImageIP)
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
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
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		upReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		upReq.Header.Set("Accept", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8")
		upReq.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
		upReq.Header.Set("User-Agent", remoteImageBrowserUA)
		upReq.Header.Set("Sec-Fetch-Dest", "image")
		upReq.Header.Set("Sec-Fetch-Mode", "no-cors")
		upReq.Header.Set("Sec-Fetch-Site", "cross-site")

		resp, err := client.Do(upReq)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if reqCtx.Err() != nil || apperr.CodeOf(err) == apperr.CodeProxyUnreachable {
			break
		}
	}
	return nil, lastErr
}

func serveSanitizedRemoteSVG(w http.ResponseWriter, r *http.Request, head []byte, rest io.Reader) {
	remLimit := maxSafeRemoteSVGBytes - len(head) + 1
	if remLimit < 1 {
		http.Error(w, "unsupported or unsafe image content type", http.StatusUnsupportedMediaType)
		return
	}
	tail, err := io.ReadAll(io.LimitReader(rest, int64(remLimit)))
	if err != nil {
		http.Error(w, "upstream read failed", http.StatusBadGateway)
		return
	}
	full := make([]byte, 0, len(head)+len(tail))
	full = append(full, head...)
	full = append(full, tail...)
	if !validateStaticSVG(full) {
		http.Error(w, "unsupported or unsafe image content type", http.StatusUnsupportedMediaType)
		return
	}
	writeControlledImageHeaders(w, "image/svg+xml; charset=utf-8", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_, _ = w.Write(full)
}

func writeControlledImageHeaders(w http.ResponseWriter, contentType, csp string) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", csp)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Type", contentType)
}
