package mcpserver

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/xuri/excelize/v2"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
)

func TestAgentReadsOfficeAttachmentsAndStreamsActivity(t *testing.T) {
	prof, _, mgr, bus, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	var word bytes.Buffer
	archive := zip.NewWriter(&word)
	doc, err := archive.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Write([]byte(`<w:document xmlns:w="urn:test"><w:body><w:p><w:r><w:t>本周已完成</w:t></w:r><w:r><w:t>产品评审</w:t></w:r></w:p></w:body></w:document>`)); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	book := excelize.NewFile()
	defer book.Close()
	if err := book.SetCellValue("Sheet1", "A1", "任务清单"); err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewSheet("下周计划"); err != nil {
		t.Fatal(err)
	}
	if err := book.SetCellValue("下周计划", "B2", "确认打样"); err != nil {
		t.Fatal(err)
	}
	sheet, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	raw := "From: demo@example.test\r\nTo: test@example.test\r\nSubject: Reports\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=two\r\n\r\n--two\r\nContent-Type: text/plain\r\n\r\nReports\r\n"
	for i, file := range [][]byte{word.Bytes(), sheet.Bytes(), []byte("first"), []byte("second")} {
		name := []string{"summary.docx", "progress.xlsx", "same.txt", "same.txt"}[i]
		raw += "--two\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"" + name + "\"\r\nContent-Transfer-Encoding: base64\r\n\r\n" + base64.StdEncoding.EncodeToString(file) + "\r\n"
	}
	raw += "--two--\r\n"
	parsed, err := mailproto.ParseRawMessage([]byte(raw))
	if err != nil || len(parsed.Attachments) != 4 {
		t.Fatalf("MIME 解析失败 %v", err)
	}
	hash, err := sess.Blobs.PutRawEML([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sess.DB.Exec(`UPDATE messages SET raw_blob_sha256=? WHERE id='m-normal'`, hash); err != nil {
		t.Fatal(err)
	}
	for i, part := range parsed.Attachments {
		_, err = sess.DB.Exec(`INSERT INTO attachments(id,message_id,part_id,filename,status) VALUES(?,'m-normal',?,?,'remote')`, fmt.Sprintf("file-%d", i), part.PartID, part.Filename)
		if err != nil {
			t.Fatal(err)
		}
	}
	snapshot := WorkspaceContextDTO{Screen: "mail", SelectedMailID: "m-normal", References: []WorkspaceReference{{Kind: "attachment", ID: "file-1"}}}
	url, key, _, revoke, err := mgr.IssueWorkspaceLease(sess, "codex", "s", "t", &snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer revoke()
	snapshot.References[0].ID = "elsewhere"
	mgr.SyncWorkspaceContext(sess.Meta.ID, WorkspaceContextDTO{Screen: "calendar"})
	state, failed := callMcpTool(t, url, key, "get_workspace_context", map[string]any{})
	if failed || !strings.Contains(state, "file-1") || !strings.Contains(state, "m-normal") {
		t.Fatal("本轮选中项被后续操作覆盖")
	}
	detail, failed := callMcpTool(t, url, key, "get_message", map[string]any{"mailId": "m-normal"})
	if failed || !strings.Contains(detail, "summary.docx") || !strings.Contains(detail, "progress.xlsx") {
		t.Fatal("邮件详情缺少附件")
	}
	var mu sync.Mutex
	var progress []events.AgentActivityPayload
	bus.Subscribe(func(name string, p any) {
		if name == events.AgentActivity {
			mu.Lock()
			defer mu.Unlock()
			progress = append(progress, p.(events.AgentActivityPayload))
		}
	})
	for i, want := range []string{"本周已完成产品评审", "确认打样", "first", "second"} {
		reply, failed := callMcpTool(t, url, key, "read_attachment", map[string]any{"attachmentId": fmt.Sprintf("file-%d", i)})
		if failed || !strings.Contains(reply, want) || strings.Contains(reply, "localPath") {
			t.Fatalf("附件 %d 读取失败 %s", i, reply)
		}
		if i == 1 && (!strings.Contains(reply, "任务清单") || !strings.Contains(reply, "下周计划")) {
			t.Fatal("缺少工作表")
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(progress) != 8 {
		t.Fatalf("预期四组成对事件，实际 %d", len(progress))
	}
	for i := 0; i < 8; i += 2 {
		first, last := progress[i], progress[i+1]
		if first.Status != "running" || last.Status != AuditAllowed || first.CallID == "" || first.CallID != last.CallID || last.MailID != "m-normal" || last.Preview == "" || last.TurnID != "t" {
			t.Fatalf("资料预览 %d 缺失", i)
		}
	}
}

func TestKnowledgePagingAndVersion(t *testing.T) {
	prof, _, mgr, _, _ := newTestEnv(t)
	folder := t.TempDir()
	name := "进度.txt"
	path := filepath.Join(folder, name)
	if err := os.WriteFile(path, []byte("中文🙂继续"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := prof.UpdateAppSettings(config.AppSettingsPatch{AgentKnowledgeDir: &folder}); err != nil {
		t.Fatal(err)
	}
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	url, key, _, done, err := mgr.IssueInternalAgentLease(sess, "claude")
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	args := map[string]any{"path": name, "limit": 3}
	raw, failed := callMcpTool(t, url, key, "read_knowledge_file", args)
	var page struct {
		Text, ContentSha256 string
		HasMore             bool
		NextOffset          int
	}
	if failed || json.Unmarshal([]byte(raw), &page) != nil || page.Text != "中文🙂" || page.NextOffset != 3 || !page.HasMore {
		t.Fatalf("首段错误 %s", raw)
	}
	args["offset"], args["version"] = page.NextOffset, page.ContentSha256
	raw, failed = callMcpTool(t, url, key, "read_knowledge_file", args)
	if failed || !strings.Contains(raw, "继续") {
		t.Fatal("续读失败")
	}
	if err := os.WriteFile(path, []byte("新版本"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, failed = callMcpTool(t, url, key, "read_knowledge_file", args); !failed {
		t.Fatal("读取时版本变化必须明确提示")
	}
	if _, failed = callMcpTool(t, url, key, "read_knowledge_file", map[string]any{"path": "../outside.txt"}); !failed {
		t.Fatal("目录越界")
	}
	if _, err := os.Stat(filepath.Join(sess.ProfileDir, "agent-materials")); !os.IsNotExist(err) {
		t.Fatal("产生了冗余常驻副本")
	}
}
