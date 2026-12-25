package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/automation"
	"omnimail/internal/mailproto"
	"omnimail/internal/mcpserver"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

type testAutomationDriver struct {
	agentharness.Driver
	started chan agentharness.TurnRequest
	release chan struct{}
}

func (d testAutomationDriver) ID() string { return "codex" }
func (d testAutomationDriver) RunTurn(ctx context.Context, req agentharness.TurnRequest, _ agentharness.EventSink) (agentharness.TurnOutcome, error) {
	d.started <- req
	select {
	case <-ctx.Done():
		return agentharness.TurnOutcome{}, ctx.Err()
	case <-d.release:
		return agentharness.TurnOutcome{Content: "测试结果"}, nil
	}
}

func testAutomations(t *testing.T) (*AgentService, *profilemgr.Session, testAutomationDriver) {
	t.Helper()
	boot := &aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}
	mgr := profilemgr.NewManager(boot, nil)
	mcp := mcpserver.NewManager(mgr, outbox.NewScheduler(nil, nil), nil)
	mgr.RegisterHook(mcp)
	svc := NewAgentService(mgr, mcp, nil)
	driver := testAutomationDriver{started: make(chan agentharness.TurnRequest, 5), release: make(chan struct{})}
	svc.drivers["codex"] = driver
	RegisterAgentLifecycleHook(mgr, svc)
	t.Cleanup(func() { mgr.Close(); mcp.Close() })
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	return svc, sess, driver
}

func awaitRun(t *testing.T, svc *AgentService, expected string) automation.Run {
	t.Helper()
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
		state, err := svc.ListAutomations("personal")
		if err != nil {
			t.Fatal(err)
		}
		if len(state.Runs) > 0 && state.Runs[0].Status == expected {
			return state.Runs[0]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("任务未达到预期状态", expected)
	return automation.Run{}
}

func TestAutomationIngestToTurn(t *testing.T) {
	svc, sess, driver := testAutomations(t)
	pipeline := NewMailPipelineCoordinator(svc.mgr, nil)
	AttachAutomationRuntime(pipeline, svc)
	_, err := sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES('a','Test','T','team@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,total_count,updated_at) VALUES ('mb','a','INBOX','inbox',1,0,1)`)
	if err != nil {
		t.Fatal(err)
	}
	task := automation.Task{Name: "周报", Enabled: true, AccountID: "a", Sender: "OWNER@example.test", Subject: "更新", Cadence: "mail", Prompt: "整理附件"}
	if _, err = svc.SaveAutomation("other", task); err == nil {
		t.Fatal("跨空间写入")
	}
	task, err = svc.SaveAutomation("personal", task)
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.RunAutomationNow("personal", task.ID, task.Revision); err == nil {
		t.Fatal("手动执行绕过来信条件")
	}
	var uid uint32
	insert := func(source syncer.IngestSource, folder, sender, subject, rfc string) string {
		t.Helper()
		uid++
		parsed := &mailproto.ParsedEmail{RFCMessageID: rfc, Subject: subject, Sender: mailproto.EmailAddress{Email: sender, Name: task.Sender}, SentAt: time.Now(), BodyText: "测试正文"}
		id, _, err := syncer.IngestMessage(sess.DB, sess.Blobs, pipeline, syncer.IngestInput{AccountID: "a", AccountEmail: "team@example.test", RemoteMailboxID: "mb", RemoteUID: uid, Source: source, Folder: folder, Parsed: parsed, ReceivedAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	const fresh = syncer.IngestSourceIncremental
	insert(syncer.IngestSourceInitial, "inbox", task.Sender, "更新", "1")
	insert(syncer.IngestSourceBackfill, "inbox", task.Sender, "更新", "2")
	insert(fresh, "inbox", "fakeowner@example.test", "更新", "3")
	insert(fresh, "spam", task.Sender, "更新", "4")
	insert(fresh, "inbox", task.Sender, "其他", "5")
	if state, err := svc.ListAutomations("personal"); err != nil || len(state.Runs) != 0 {
		t.Fatal("旧信、冒名发件人或无关主题触发任务", err)
	}
	svc.mcpMgr.SyncWorkspaceContext("personal", mcpserver.WorkspaceContextDTO{Screen: "calendar"})
	id := insert(fresh, "inbox", "Owner@example.test", "工作更新", "6")
	insert(fresh, "inbox", task.Sender, "工作更新", "6")
	select {
	case req := <-driver.started:
		if !strings.Contains(req.Prompt, id) || strings.Contains(req.Prompt, "测试正文") || req.McpEndpointURL == "" || req.RemoteSessionID != "" {
			t.Fatal("应绑定原信并按需获取资料")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("未收到驱动调用")
	}
	if err := svc.DeleteAutomation("personal", task.ID, task.Revision); err == nil {
		t.Fatal("运行中不应删除")
	}
	close(driver.release)
	run := awaitRun(t, svc, "completed")
	turns, err := svc.GetSessionTurns(run.SessionID)
	if err != nil || len(turns) != 2 || turns[1].Content != "测试结果" {
		t.Fatal("未正确记录会话", err)
	}
	if svc.mcpMgr.GetWorkspaceContext("personal").Screen != "calendar" {
		t.Fatal("覆盖了实际工作台")
	}
	state, err := svc.ListAutomations("personal")
	if err != nil || len(state.Runs) != 1 {
		t.Fatal("重复执行", err)
	}
}

func TestAutomationsStopAndLock(t *testing.T) {
	svc, sess, driver := testAutomations(t)
	task, err := svc.SaveAutomation("personal", automation.Task{Name: "汇总", Enabled: true, Cadence: "daily", LocalTime: "09:10", Prompt: "汇总"})
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.RunAutomationNow("personal", task.ID, task.Revision); err != nil {
		t.Fatal(err)
	}
	select {
	case <-driver.started:
	case <-time.After(4 * time.Second):
		t.Fatal("手动执行未唤醒")
	}
	run := awaitRun(t, svc, "running")
	if err = svc.CancelTurn(run.TurnID); err != nil {
		t.Fatal(err)
	}
	awaitRun(t, svc, "interrupted")
	pin := "123456"
	if _, err := svc.mgr.UpdateProfile(profilemgr.UpdateProfileRequest{ID: "personal", NewPIN: &pin}); err != nil {
		t.Fatal(err)
	}
	if err = svc.RunAutomationNow("personal", task.ID, task.Revision); err != nil {
		t.Fatal(err)
	}
	select {
	case <-driver.started:
	case <-time.After(4 * time.Second):
		t.Fatal("再次执行未唤醒")
	}
	if err = svc.mgr.LockProfile("personal"); err != nil {
		t.Fatal(err)
	}
	if sess.Ctx.Err() == nil {
		t.Fatal("锁定未取消任务")
	}
	if _, err = svc.ListAutomations("personal"); err == nil {
		t.Fatal("锁定后仍可读取")
	}
}
