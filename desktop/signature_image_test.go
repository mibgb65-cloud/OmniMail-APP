package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

func TestSignatureBinaryUploadAndScheduledMessage(t *testing.T) {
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
	handler := wrapAssetHandler(http.NotFoundHandler(), mgr)
	upload := func(profile string, data []byte, expected int) outbox.DraftInlineImageDTO {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, signatureImagePath, bytes.NewReader(data))
		req.Header.Set("X-OmniMail-Profile", profile)
		req.Header.Set("Content-Type", "image/png")
		req.ContentLength = -1
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != expected {
			t.Fatalf("上传状态 %d，期望 %d", rec.Code, expected)
		}
		var result outbox.DraftInlineImageDTO
		if expected == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	var data bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.NoCompression}
	if err := encoder.Encode(&data, image.NewRGBA(image.Rect(0, 0, 256, 96))); err != nil {
		t.Fatal(err)
	}
	profile := sess.Meta.ID
	upload("other", data.Bytes(), 403)
	upload(profile, nil, 400)
	upload(profile, []byte("<svg/>"), 415)
	upload(profile, data.Bytes()[:48], 415)
	upload(profile, make([]byte, outbox.MaxInlineImageBytes+1), 413)
	img := upload(profile, data.Bytes(), 200)
	unused := upload(profile, data.Bytes(), 200)
	if img.SizeBytes <= 64<<10 || !strings.HasPrefix(img.URL, "/omnimail-cid/simg-") {
		t.Fatal("大图未转为短引用")
	}
	acc, err := accounts.Create(sess.DB, sess.Vault, accounts.ConnectRequest{Email: "signature@example.test", Provider: "gmail", SkipProbe: true})
	if err != nil {
		t.Fatal(err)
	}
	setSignature := func(html string) {
		t.Helper()
		if _, err := accounts.Update(sess.DB, sess.Vault, accounts.UpdateRequest{ID: acc.ID, SignatureHTML: &html}); err != nil {
			t.Fatal(err)
		}
	}
	setSignature(strings.Repeat(`<img src="`+img.URL+`" alt="logo" />`, 2))
	if _, err := sess.DB.Exec(`UPDATE draft_inline_images SET created_at=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.Blobs.CleanOrphanBlobs(sess.DB); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		url  string
		code int
	}{{unused.URL, 404}, {img.URL, 200}} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, item.url, nil))
		if rec.Code != item.code || item.code == 200 && !bytes.Equal(rec.Body.Bytes(), data.Bytes()) {
			t.Fatal("清理后图片引用或预览字节不匹配")
		}
	}
	draft, err := outbox.CreateDraft(sess.DB, config.AppSettings{AutoAppendSignature: true}, outbox.CreateDraftRequest{
		Mode: "new", AccountID: acc.ID, PrefillTo: []string{"test@example.test"}, Subject: "签名图片", Body: "正文",
	})
	if err != nil || strings.Count(draft.BodyHTML, img.URL) != 2 {
		t.Fatalf("草稿未带入签名图片: %v", err)
	}
	setSignature("")
	if _, err := sess.Blobs.CleanOrphanBlobs(sess.DB); err != nil {
		t.Fatal(err)
	}
	scheduler := outbox.NewScheduler(nil, nil)
	job, err := scheduler.SendDraft(sess, outbox.SendDraftRequest{DraftID: draft.ID, ScheduledAtUnixMs: time.Now().Add(time.Hour).UnixMilli()})
	if err != nil {
		t.Fatal(err)
	}
	var sha string
	if err := sess.DB.QueryRow(`SELECT raw_mime_sha256 FROM outbox_jobs WHERE id=?`, job.ID).Scan(&sha); err != nil {
		t.Fatal(err)
	}
	raw, err := sess.Blobs.GetRawEML(sha)
	if err != nil {
		t.Fatal(err)
	}
	mail, err := mailproto.ParseRawMessage(raw)
	if err != nil || strings.Count(mail.BodyHTML, "cid:"+img.ContentID) != 2 || strings.Contains(mail.BodyHTML, img.URL) {
		t.Fatalf("发出的 HTML 未正确替换签名图片引用: %v", err)
	}
	if len(mail.Attachments) != 1 || !mail.Attachments[0].IsInline || !bytes.Equal(mail.Attachments[0].Data, data.Bytes()) {
		t.Fatal("内嵌图应按引用去重并保留原始字节")
	}
	if _, err := outbox.LoadDraftInlineImages(sess, `<img src="`+unused.URL+`">`); err == nil {
		t.Fatal("丢失的签名图应提示重新插入")
	}
}
