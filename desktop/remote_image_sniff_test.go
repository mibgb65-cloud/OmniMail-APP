package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
)

func TestResolveSafeRasterImageMagicAndAliases(t *testing.T) {
	avif := []byte{0x00, 0x00, 0x00, 0x1c, 'f', 't', 'y', 'p', 'a', 'v', 'i', 'f', 0, 0, 0, 0}
	if ct, ok := resolveSafeRasterImageContentType("application/octet-stream", avif); !ok || ct != "image/avif" {
		t.Fatalf("AVIF 魔数应在 octet-stream 下识别为 image/avif: ct=%q ok=%v", ct, ok)
	}
	pngWithXMP := append(append([]byte{}, tinyPNG...), []byte(`<?xml version="1.0"?><svg></svg>`)...)
	if ct, ok := resolveSafeRasterImageContentType("binary/octet-stream", pngWithXMP); !ok || ct != "image/png" {
		t.Fatalf("含 XMP/XML 元数据的 PNG 不应被误判拒绝: ct=%q ok=%v", ct, ok)
	}
	if ct, ok := resolveSafeRasterImageContentType("image/pjpeg", []byte{0x01, 0x02, 0x03}); !ok || ct != "image/jpeg" {
		t.Fatalf("image/pjpeg 别名应规范化为 image/jpeg: ct=%q ok=%v", ct, ok)
	}
	if _, ok := resolveSafeRasterImageContentType("text/html", []byte("<html><body>err</body></html>")); ok {
		t.Fatal("HTML 错误页必须拒绝")
	}
}

func TestValidateStaticSVGSecurityBoundaries(t *testing.T) {
	cleanSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><defs><linearGradient id="g"><stop offset="0%" stop-color="#111"/></linearGradient></defs><path fill="url(#g)" d="M0 0h24v24H0z"/></svg>`
	if !validateStaticSVG([]byte(cleanSVG)) {
		t.Fatal("合法静态 SVG 图标应放行")
	}
	unsafeCases := []string{
		`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><rect width="10" height="10"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div>x</div></foreignObject></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><image href="https://evil.test/track.png"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><rect width="1" height="1"/></a></svg>`,
		`<!DOCTYPE svg [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><svg>&xxe;</svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><style>@import url("https://evil.test/a.css");</style></svg>`,
	}
	for i, raw := range unsafeCases {
		if validateStaticSVG([]byte(raw)) {
			t.Errorf("不安全 SVG #%d 未被拦截", i)
		}
	}
}

func TestControlledRemoteImageServesSafeSVGAndBrowserUA(t *testing.T) {
	const safeSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><circle cx="16" cy="16" r="14" fill="#2563eb"/></svg>`
	avifBytes := []byte{0x00, 0x00, 0x00, 0x1c, 'f', 't', 'y', 'p', 'a', 'v', 'i', 'f', 0, 0, 0, 0}
	var gotUA string

	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		switch r.URL.Path {
		case "/logo.svg":
			w.Header().Set("Content-Type", "image/svg+xml")
			_, _ = io.WriteString(w, safeSVG)
		case "/hero.avif":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(avifBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer proxySrv.Close()

	root := t.TempDir()
	store := &DesktopStateStore{configRoot: filepath.Join(root, "cfg"), localRoot: filepath.Join(root, "local"), installDir: filepath.Join(root, "app")}
	svc := NewDesktopService(store, LaunchIntent{})
	if _, err := svc.CompleteInitialSetup(InitialSetupInput{
		DataDir: filepath.Join(root, "data"), Preferences: DesktopPreferences{ThemePreference: "light", ResolvedTheme: "light", Language: "zh-CN"},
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
	acc, err := accounts.Create(sess.DB, sess.Vault, accounts.ConnectRequest{
		Email: "svg-img@gmail.com", Provider: "gmail", SkipProbe: true,
		Proxy: &config.AccountProxy{Mode: config.ProxyModeCustom, Protocol: "http", Address: proxySrv.Listener.Addr().String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	sanitized, _ := security.SanitizeMailHTML(`<img src="http://cdn.example.test/logo.svg"><img src="http://cdn.example.test/hero.avif">`, nil)
	_, _ = sess.DB.Exec(`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('t1',?,'s',1)`, acc.ID)
	_, _ = sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,body_html_sanitized,sent_at,received_at,has_remote_images,remote_images_allowed) VALUES('m1',?,'t1','inbox',?,1,1,1,1)`, acc.ID, sanitized)

	handler := wrapAssetHandler(http.NotFoundHandler(), mgr)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, security.BuildProxiedRemoteImageURL("m1", "http://cdn.example.test/logo.svg"), nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "image/svg+xml") ||
		!strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Body.String() != safeSVG {
		t.Fatalf("安全静态 SVG 转发异常: status=%d ct=%q csp=%q", rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Content-Security-Policy"))
	}
	if !strings.Contains(gotUA, "Chrome/") || strings.Contains(gotUA, "OmniMailImageProxy") {
		t.Fatalf("上游应收到标准浏览器 User-Agent: %q", gotUA)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, security.BuildProxiedRemoteImageURL("m1", "http://cdn.example.test/hero.avif"), nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/avif" || !bytes.Equal(rec.Body.Bytes(), avifBytes) {
		t.Fatalf("octet-stream AVIF 图片转发失败: status=%d ct=%q", rec.Code, rec.Header().Get("Content-Type"))
	}
}
