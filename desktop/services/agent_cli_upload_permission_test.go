package services

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
)

type uploadCaptureDriver struct {
	agentharness.Driver
	requests chan agentharness.TurnRequest
}

func (d *uploadCaptureDriver) ID() string { return "codex" }

func (d *uploadCaptureDriver) RunTurn(ctx context.Context, req agentharness.TurnRequest, _ agentharness.EventSink) (agentharness.TurnOutcome, error) {
	d.requests <- req
	return agentharness.TurnOutcome{Content: "已读取"}, nil
}

func waitIdleTurn(t *testing.T, svc *AgentService, sessionID string) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for svc.sessionBusy(sessionID) {
		if time.Now().After(deadline) {
			t.Fatal("等待智能体回合结束超时")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCLIAgentTurnPreparesUploadsAndAdvancedPermissions(t *testing.T) {
	svc, sess, _ := testAutomations(t)
	capDriver := &uploadCaptureDriver{requests: make(chan agentharness.TurnRequest, 1)}
	svc.drivers["codex"] = capDriver
	enabled := true
	if _, err := svc.mgr.UpdateAppSettings(config.AppSettingsPatch{OmniAdvancedPermissions: &enabled}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	textPath := filepath.Join(dir, "note.txt")
	imagePath := filepath.Join(dir, "pixel.png")
	if err := writeTestFile(textPath, "报价合计 42 万元"); err != nil {
		t.Fatal(err)
	}
	if err := writeTestPNG(imagePath); err != nil {
		t.Fatal(err)
	}
	uploads, err := svc.StageOmniUploads([]string{textPath, imagePath})
	if err != nil || len(uploads) != 2 {
		t.Fatal(uploads, err)
	}
	workspace := &mcpserver.WorkspaceContextDTO{
		ProfileID: sess.Meta.ID, Screen: "mail",
		References: []mcpserver.WorkspaceReference{
			{Kind: "upload", ID: uploads[0].ID},
			{Kind: "date", ID: "2026-12-29"},
			{Kind: "upload", ID: uploads[1].ID},
		},
	}
	out, err := svc.SendTurn(context.Background(), SendAgentTurnRequest{
		Engine: "codex", Prompt: "读取附件", WorkspaceContext: workspace,
	})
	if err != nil {
		t.Fatal(err)
	}
	var req agentharness.TurnRequest
	select {
	case req = <-capDriver.requests:
	case <-time.After(4 * time.Second):
		t.Fatal("未收到驱动请求")
	}
	if !req.AdvancedPermissions || len(req.Images) != 1 || req.Images[0].Name != "pixel.png" || req.Images[0].MimeType != "image/png" || len(req.Images[0].Data) == 0 {
		t.Fatalf("驱动未收到图片或高级权限：%+v images=%d", req, len(req.Images))
	}
	if !strings.Contains(req.Prompt, "报价合计 42 万元") || !strings.Contains(req.Prompt, "pixel.png") {
		t.Fatalf("提示未附带上传文件内容：%s", req.Prompt)
	}
	if !strings.Contains(req.Prompt, `"kind":"date"`) || strings.Contains(req.Prompt, `"kind":"upload"`) {
		t.Fatalf("工作空间引用未剥离上传项：%s", req.Prompt)
	}
	if strings.Contains(out.UserTurn.Content, "报价合计") || !strings.Contains(out.UserTurn.Content, "读取附件") {
		t.Fatalf("会话记录混入了上传正文：%q", out.UserTurn.Content)
	}
	if len(out.UserTurn.Attachments) != 2 || out.UserTurn.Attachments[0].ID != uploads[0].ID ||
		out.UserTurn.Attachments[0].IsImage || out.UserTurn.Attachments[1].ID != uploads[1].ID ||
		out.UserTurn.Attachments[1].Name != "pixel.png" || !out.UserTurn.Attachments[1].IsImage {
		t.Fatalf("用户消息附件元数据错误：%+v", out.UserTurn.Attachments)
	}
	waitIdleTurn(t, svc, out.Session.ID)
	turns, err := svc.GetSessionTurns(out.Session.ID)
	if err != nil || len(turns) != 2 || len(turns[0].Attachments) != 2 || turns[0].Attachments[1].ID != uploads[1].ID {
		t.Fatalf("历史消息未保留附件：%+v %v", turns, err)
	}

	// 上传文件被替换后必须拒绝执行并保持原会话记录。
	staged := filepath.Join(sess.ProfileDir, "omni-uploads", uploads[0].ID)
	if err := os.WriteFile(staged, []byte("篡改内容"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = svc.SendTurn(context.Background(), SendAgentTurnRequest{
		Engine: "codex", Prompt: "再次读取", WorkspaceContext: &mcpserver.WorkspaceContextDTO{
			ProfileID: sess.Meta.ID, Screen: "mail",
			References: []mcpserver.WorkspaceReference{{Kind: "upload", ID: uploads[0].ID}},
		},
	})
	if err == nil {
		t.Fatal("上传文件被修改后仍被接受")
	}
}

func TestCLIAgentAutomationUsesAdvancedPermissions(t *testing.T) {
	svc, sess, _ := testAutomations(t)
	capDriver := &uploadCaptureDriver{requests: make(chan agentharness.TurnRequest, 1)}
	svc.drivers["codex"] = capDriver
	settings := config.DefaultAppSettings()
	if !settings.OmniAdvancedPermissions {
		t.Fatal("命令行与高级权限应默认开启")
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	defer cancel()
	workspace := &mcpserver.WorkspaceContextDTO{ProfileID: sess.Meta.ID, Screen: "mail", Automated: true}
	svc.executeTurnAsync(ctx, cancel, sess, capDriver, agentharness.AgentSessionDTO{ID: "s-auto"}, "t-auto", "", "", "后台任务", "", "", settings, workspace, nil, settings.OmniAdvancedPermissions)
	select {
	case req := <-capDriver.requests:
		if !req.AdvancedPermissions {
			t.Fatal("后台自动化未继承高级权限")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("未收到驱动请求")
	}
}

func TestPerCommandPermissionDoesNotCacheSessionGrant(t *testing.T) {
	contacts, sess := directoryFixture(t)
	agent := NewAgentService(contacts.mgr, nil, nil)
	profile := sess.Meta.ID
	sink := &serviceTurnSink{svc: agent, profileID: profile, sessionID: "s-cmd", turnID: "t-cmd", engine: "codex"}
	done := make(chan agentharness.PermissionDecision, 1)
	go func() {
		done <- sink.RequestToolPermission(context.Background(), agentharness.ToolPermissionRequest{
			ToolName: "Bash", Summary: "执行本机命令", PerCommand: true,
		})
	}()
	pending := waitPendingPermission(t, agent, 1)
	if !pending[0].PerCommand {
		t.Fatalf("审批请求缺少 PerCommand：%+v", pending[0])
	}
	if err := agent.ResolveToolPermission(pending[0].RequestID, string(agentharness.PermissionAllowSession)); err != nil {
		t.Fatal(err)
	}
	if got := <-done; got != agentharness.PermissionAllowOnce {
		t.Fatalf("逐条命令不应升级为本会话授权：%v", got)
	}
	if agent.hasSessionGrant(profile, "s-cmd", "Bash") {
		t.Fatal("逐条命令写入了本会话授权")
	}
	go func() {
		done <- sink.RequestToolPermission(context.Background(), agentharness.ToolPermissionRequest{
			ToolName: "Bash", Summary: "再次执行", PerCommand: true,
		})
	}()
	pending = waitPendingPermission(t, agent, 1)
	if err := agent.ResolveToolPermission(pending[0].RequestID, string(agentharness.PermissionAllowOnce)); err != nil {
		t.Fatal(err)
	}
	if got := <-done; got != agentharness.PermissionAllowOnce {
		t.Fatalf("第二次逐条命令未重新确认：%v", got)
	}
}
