package services

import (
	"context"
	"strings"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
)

func TestOmniRunCommandNeedsAdvancedPermission(t *testing.T) {
	var toolsSeen string
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			toolsSeen = input
			return toolReply(toolRequest{"run_command", `{"command":"echo omni-command-ok"}`})
		}
		return textReply("命令不可用")
	})
	disabled := false
	if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{OmniAdvancedPermissions: &disabled}); err != nil {
		t.Fatal(err)
	}
	out := f.send(f.request())
	turn := f.wait(out, "completed")
	if strings.Contains(toolsSeen, `"name":"run_command"`) {
		t.Fatal("未开启高级权限时暴露了 run_command")
	}
	if len(turn.ToolTraces) == 0 || turn.ToolTraces[0].ToolName != "invalid_call" || turn.ToolTraces[0].Status != "invalid" {
		t.Fatal(turn.ToolTraces)
	}
}

func TestOmniRunCommandAlwaysConfirmsEvenAuto(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			if !strings.Contains(input, `"name":"run_command"`) {
				t.Error("默认开启高级权限后缺少 run_command")
			}
			return toolReply(toolRequest{"run_command", `{"command":"echo omni-command-ok","timeoutSeconds":10}`})
		}
		if !strings.Contains(input, "omni-command-ok") || !strings.Contains(input, "退出码：0") {
			t.Error("模型未收到命令输出")
		}
		return textReply("已执行命令")
	})
	req := f.request()
	req.ApprovalMode = "auto"
	out := f.send(req)
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "run_command" || !strings.Contains(turn.Progress.Omni.Waiting.Detail, "echo omni-command-ok") {
		t.Fatal(turn.Progress.Omni.Waiting)
	}
	f.decide(turn, "allow", "")
	done := f.wait(out, "completed")
	if len(done.ToolTraces) != 1 || done.ToolTraces[0].ToolName != "run_command" || done.ToolTraces[0].Status != "allowed" {
		t.Fatal(done.ToolTraces)
	}
}

func TestOmniRunCommandDenied(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"run_command", `{"command":"echo should-not-run"}`})
		}
		if !strings.Contains(input, "用户跳过") {
			t.Error("拒绝后未告知模型")
		}
		return textReply("已跳过")
	})
	out := f.send(f.request())
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "run_command" {
		t.Fatal(turn.Progress.Omni.Waiting)
	}
	f.decide(turn, "deny", "")
	done := f.wait(out, "completed")
	if len(done.ToolTraces) != 1 || done.ToolTraces[0].Status != "denied" {
		t.Fatal(done.ToolTraces)
	}
}

func TestOmniUploadTextAndImage(t *testing.T) {
	dir := t.TempDir()
	textPath := dir + "/note.txt"
	if err := writeTestFile(textPath, "报价合计 42 万元"); err != nil {
		t.Fatal(err)
	}
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"read_selected_mail", `{"ref":"M1","offset":0}`})
		}
		if !strings.Contains(input, "报价合计 42 万元") {
			t.Error("模型未收到上传文本")
		}
		return textReply("已读取上传文件")
	})
	uploads, err := f.svc.StageOmniUploads([]string{textPath})
	if err != nil || len(uploads) != 1 || uploads[0].IsImage || uploads[0].Name != "note.txt" {
		t.Fatal(uploads, err)
	}
	req := SendAgentTurnRequest{Engine: "omni", Prompt: "总结上传文件", WorkspaceContext: &mcpserver.WorkspaceContextDTO{
		ProfileID: f.sess.Meta.ID, Screen: "mail", References: []mcpserver.WorkspaceReference{{Kind: "upload", ID: uploads[0].ID}},
	}}
	out := f.send(req)
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "read_selected_mail" || !strings.Contains(turn.Progress.Omni.Waiting.Detail, "note.txt") {
		t.Fatal(turn.Progress.Omni.Waiting)
	}
	f.decide(turn, "allow", "")
	done := f.wait(out, "completed")
	if done.Progress.Omni.Sources[0].Kind != "upload" || done.Progress.Omni.Sources[0].Label != "note.txt" {
		t.Fatal(done.Progress.Omni.Sources)
	}
}

func TestOmniUploadImagePayloadAndInvalidFile(t *testing.T) {
	dir := t.TempDir()
	imagePath := dir + "/pixel.png"
	if err := writeTestPNG(imagePath); err != nil {
		t.Fatal(err)
	}
	badPath := dir + "/bad.exe"
	if err := writeTestFile(badPath, "MZ"); err != nil {
		t.Fatal(err)
	}
	f := newOmniFixture(t, false, func(n int, input string) string {
		if n == 1 {
			return toolReply(toolRequest{"read_selected_mail", `{"ref":"M1","offset":0}`})
		}
		if !strings.Contains(input, `"image_url"`) || !strings.Contains(input, "data:image/png;base64,") {
			t.Error("图片未作为多模态内容发送")
		}
		return textReply("看到了图片")
	})
	if _, err := f.svc.StageOmniUploads([]string{badPath}); err == nil {
		t.Fatal("接受了不支持的文件格式")
	}
	uploads, err := f.svc.StageOmniUploads([]string{imagePath})
	if err != nil || len(uploads) != 1 || !uploads[0].IsImage || uploads[0].MimeType != "image/png" {
		t.Fatal(uploads, err)
	}
	req := SendAgentTurnRequest{Engine: "omni", Prompt: "看看图片", WorkspaceContext: &mcpserver.WorkspaceContextDTO{
		ProfileID: f.sess.Meta.ID, Screen: "mail", References: []mcpserver.WorkspaceReference{{Kind: "upload", ID: uploads[0].ID}},
	}}
	out := f.send(req)
	if len(out.UserTurn.Attachments) != 1 || out.UserTurn.Attachments[0].ID != uploads[0].ID ||
		out.UserTurn.Attachments[0].Name != "pixel.png" || out.UserTurn.Attachments[0].MimeType != "image/png" ||
		!out.UserTurn.Attachments[0].IsImage {
		t.Fatalf("Omni 用户消息缺少图片附件：%+v", out.UserTurn.Attachments)
	}
	turn := f.wait(out, "waiting_permission")
	if turn.Progress.Omni.Waiting.Kind != "read_selected_mail" || !strings.Contains(turn.Progress.Omni.Waiting.Detail, "图片") {
		t.Fatal(turn.Progress.Omni.Waiting)
	}
	f.decide(turn, "allow", "")
	f.wait(out, "completed")
	turns, err := f.svc.GetSessionTurns(out.Session.ID)
	if err != nil || len(turns) != 2 || len(turns[0].Attachments) != 1 || turns[0].Attachments[0].ID != uploads[0].ID {
		t.Fatalf("Omni 历史消息未保留图片附件：%+v %v", turns, err)
	}
}

func TestOmniUploadModifiedAfterStageRejected(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/change.txt"
	if err := writeTestFile(path, "原始内容"); err != nil {
		t.Fatal(err)
	}
	f := newOmniFixture(t, false, func(int, string) string { return textReply("不应调用") })
	uploads, err := f.svc.StageOmniUploads([]string{path})
	if err != nil || len(uploads) != 1 {
		t.Fatal(uploads, err)
	}
	staged := f.sess.ProfileDir + "/omni-uploads/" + uploads[0].ID
	if err := writeTestFile(staged, "被替换"); err != nil {
		t.Fatal(err)
	}
	req := SendAgentTurnRequest{Engine: "omni", Prompt: "读取", WorkspaceContext: &mcpserver.WorkspaceContextDTO{
		ProfileID: f.sess.Meta.ID, Screen: "mail", References: []mcpserver.WorkspaceReference{{Kind: "upload", ID: uploads[0].ID}},
	}}
	if _, err := f.svc.SendTurn(context.Background(), req); err == nil {
		t.Fatal("文件变更后仍被接受")
	}
}
