package main

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
)

var tinyPNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
	0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
	0x42, 0x60, 0x82,
}

func TestControlledRemoteImageRoutesThroughAuthenticatedAccountProxyAndFailsClosed(t *testing.T) {
	var proxyOnline atomic.Bool
	proxyOnline.Store(true)
	var proxyAuthedHits, upstreamHits atomic.Int32

	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !proxyOnline.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("imguser:imgpass"))
		if r.Header.Get("Proxy-Authorization") != wantAuth {
			w.Header().Set("Proxy-Authenticate", `Basic realm="proxy"`)
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		if r.Method == http.MethodConnect {
			t.Errorf("明文 http:// 外链图片不应走 CONNECT :80，实际收到 CONNECT %s", r.Host)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		proxyAuthedHits.Add(1)
		if r.URL.Path == "/svg" {
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = io.WriteString(w, `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
			return
		}
		upstreamHits.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(tinyPNG)
	}))
	defer proxySrv.Close()

	root := t.TempDir()
	store := &DesktopStateStore{
		configRoot: filepath.Join(root, "cfg"),
		localRoot:  filepath.Join(root, "local"),
		installDir: filepath.Join(root, "app"),
	}
	svc := NewDesktopService(store, LaunchIntent{})
	if _, err := svc.CompleteInitialSetup(InitialSetupInput{
		DataDir:     filepath.Join(root, "data"),
		Preferences: DesktopPreferences{ThemePreference: "system", ResolvedTheme: "light", Language: "zh-CN"},
	}); err != nil {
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

	proxyCfg := config.AccountProxy{
		Mode:     config.ProxyModeCustom,
		Protocol: "http",
		Address:  proxySrv.Listener.Addr().String(),
		Username: "imguser",
		Password: "imgpass",
	}
	acc, err := accounts.Create(sess.DB, sess.Vault, accounts.ConnectRequest{
		Email: "proxy-img@gmail.com", Provider: "gmail", SkipProbe: true, Proxy: &proxyCfg,
	})
	if err != nil {
		t.Fatal(err)
	}

	const imgURL = "http://cdn.example.test/banner.png"
	const svgURL = "http://cdn.example.test/evil.svg"
	sanitized, _ := security.SanitizeMailHTML(
		`<img src="`+imgURL+`"><img src="http://cdn.example.test/svg"><div style="background-image:url('`+svgURL+`')"></div>`,
		nil,
	)
	if _, err := sess.DB.Exec(`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('t1',?,'s',1)`, acc.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,body_html_sanitized,sent_at,received_at,has_remote_images,remote_images_allowed)
		VALUES('m1',?,'t1','inbox',?,1,1,1,0)`, acc.ID, sanitized); err != nil {
		t.Fatal(err)
	}

	handler := wrapAssetHandler(http.NotFoundHandler(), mgr)
	proxiedPath := security.BuildProxiedRemoteImageURL("m1", imgURL)

	// 1. 未放行外链图片时拒绝转发
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, proxiedPath, nil))
	if rec.Code != http.StatusForbidden || proxyAuthedHits.Load() != 0 {
		t.Fatalf("未放行外链时应 403 且零网络请求: status=%d hits=%d", rec.Code, proxyAuthedHits.Load())
	}

	// 2. 放行后经账户加密账密代理拉取图片，且兼容 ?retry= 参数
	if _, err := sess.DB.Exec(`UPDATE messages SET remote_images_allowed=1 WHERE id='m1'`); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, proxiedPath+"?retry=123", nil))
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), tinyPNG) || proxyAuthedHits.Load() != 1 || upstreamHits.Load() != 1 {
		t.Fatalf("经账户代理拉取图片失败: status=%d hits=%d/%d", rec.Code, proxyAuthedHits.Load(), upstreamHits.Load())
	}

	// 3. 禁止伪造未在该邮件中入库的任意 URL 或本机内网 SSRF 地址
	unlistedPath := security.BuildProxiedRemoteImageURL("m1", "http://cdn.example.test/other.png")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, unlistedPath, nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("未入库 URL 应拦截: status=%d", rec.Code)
	}
	ssrfPath := security.BuildProxiedRemoteImageURL("m1", "http://127.0.0.1:8080/a.png")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ssrfPath, nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("本机回环图片地址应拦截: status=%d", rec.Code)
	}

	// 4. SVG 内容必须拦截防 XSS
	svgPath := security.BuildProxiedRemoteImageURL("m1", "http://cdn.example.test/svg")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, svgPath, nil))
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("SVG 响应应拦截: status=%d", rec.Code)
	}

	// 5. 专用代理离线或账密错误时严格阻断（502），绝不直连
	proxyOnline.Store(false)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, proxiedPath, nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("专用代理离线时应 502 阻断: status=%d", rec.Code)
	}
}
