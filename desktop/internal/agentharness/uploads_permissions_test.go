package agentharness

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdvancedPermissionArgsAndPolicy(t *testing.T) {
	off := strings.Join(codexTurnArgs("http://127.0.0.1:42891/mcp", false), " ")
	if !strings.Contains(off, "--disable shell_tool") {
		t.Fatalf("关闭高级权限时必须禁用 shell_tool: %s", off)
	}
	on := strings.Join(codexTurnArgs("http://127.0.0.1:42891/mcp", true), " ")
	if strings.Contains(on, "shell_tool") {
		t.Fatalf("开启高级权限时应启用 shell_tool: %s", on)
	}
	sandbox, approval := codexPolicy(TurnRequest{AdvancedPermissions: true})
	if sandbox != "danger-full-access" || approval != "untrusted" {
		t.Fatalf("高级权限线程策略错误: %s %s", sandbox, approval)
	}
	sandbox, approval = codexPolicy(TurnRequest{})
	if sandbox != "read-only" || approval != "never" {
		t.Fatalf("默认线程策略错误: %s %s", sandbox, approval)
	}
	if !strings.Contains(BuildSystemPrompt("", "", "", true), "per-command user approval") ||
		!strings.Contains(BuildSystemPrompt("", "", "", false), "Advanced permissions are disabled") {
		t.Fatal("系统提示未按高级权限开关区分")
	}
}

func TestCommandPermissionRequiresAdvancedAndPerCommand(t *testing.T) {
	input := json.RawMessage(`{"command":["bash","-lc","echo hi"],"cwd":"/tmp"}`)
	off := EvaluateToolCallPermissionWithPolicy("Bash", input, PermissionPolicy{})
	if off.Decision != "hard_deny" || !strings.Contains(off.Summary, "未开启命令行与高级权限") {
		t.Fatalf("关闭高级权限未拦截命令: %+v", off)
	}
	on := EvaluateToolCallPermissionWithPolicy("Bash", input, PermissionPolicy{AdvancedPermissions: true})
	if on.Decision != "ask_user" || !on.PerCommand || !strings.Contains(on.Summary, "bash -lc echo hi") {
		t.Fatalf("开启高级权限后命令应逐条确认: %+v", on)
	}
	sink := &approvalTestSink{decision: PermissionAllowSession}
	allowed, _, _ := ResolveSinkPermissionWithPolicy(context.Background(), sink, "Bash", input, PermissionPolicy{AdvancedPermissions: true})
	if !allowed || len(sink.prompts) != 1 || !sink.prompts[0].PerCommand {
		t.Fatalf("命令审批未标记 PerCommand: %+v", sink.prompts)
	}
	traces := &approvalTestSink{decision: PermissionDeny}
	allowed, _, _ = ResolveSinkPermissionWithPolicy(context.Background(), traces, "Bash", input, PermissionPolicy{})
	if allowed || len(traces.prompts) != 0 {
		t.Fatal("关闭高级权限的命令请求不应弹窗")
	}
}

func TestImageInputBuilders(t *testing.T) {
	img := ImageAttachment{Name: "a.png", MimeType: "image/png", Data: []byte{1, 2, 3}}
	blocks, err := buildStreamJsonUserContent("看看图", []ImageAttachment{img})
	if err != nil || len(blocks) != 2 || blocks[1]["type"] != "image" {
		t.Fatalf("stream-json 图片内容块错误: %+v err=%v", blocks, err)
	}
	source, _ := blocks[1]["source"].(map[string]string)
	if source["type"] != "base64" || source["media_type"] != "image/png" || source["data"] != "AQID" {
		t.Fatalf("图片编码错误: %+v", source)
	}
	agy, err := agyPromptBlocks("看看图", []ImageAttachment{img})
	if err != nil || len(agy) != 2 || agy[1]["type"] != "image" || agy[1]["mimeType"] != "image/png" || agy[1]["data"] != "AQID" {
		t.Fatalf("ACP 图片内容块错误: %+v err=%v", agy, err)
	}
	bad := ImageAttachment{Name: "a.bmp", MimeType: "image/bmp", Data: []byte{1}}
	if _, err := buildStreamJsonUserContent("x", []ImageAttachment{bad}); err == nil {
		t.Fatal("stream-json 接受了无效图片")
	}
	if _, err := agyPromptBlocks("x", []ImageAttachment{bad}); err == nil {
		t.Fatal("ACP 接受了无效图片")
	}
}

func TestCodexTurnImageFilesAreTemporary(t *testing.T) {
	dir := t.TempDir()
	images := []ImageAttachment{
		{Name: "a.png", MimeType: "image/png", Data: []byte("png")},
		{Name: "b.jpg", MimeType: "image/jpeg", Data: []byte("jpg")},
	}
	paths, cleanup, err := writeTurnImageFiles(dir, images)
	if err != nil || len(paths) != 2 {
		t.Fatalf("写入 Codex 图片失败: paths=%v err=%v", paths, err)
	}
	raw, err := os.ReadFile(paths[0])
	if err != nil || string(raw) != "png" || filepath.Ext(paths[1]) != ".jpg" {
		t.Fatalf("图片文件内容错误: %q err=%v", raw, err)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(paths[0])); !os.IsNotExist(err) {
		t.Fatalf("本轮结束后未清理图片临时目录: %v", err)
	}
	if _, cleanup, err := writeTurnImageFiles(dir, []ImageAttachment{{MimeType: "image/gif", Data: []byte("g")}}); err == nil {
		cleanup()
		t.Fatal("Codex 接受了不支持的图片类型")
	}
}

func TestCodexApprovalRequestUsesPerCommandPolicy(t *testing.T) {
	run := func(advanced bool, sink *approvalTestSink) string {
		var out bytes.Buffer
		rpc := newStdioRPC(&out, strings.NewReader(""))
		acc := &codexTurnAccumulator{
			rpc: rpc, sink: sink, ctx: context.Background(), workDir: t.TempDir(),
			advancedPermissions: advanced,
			outcome:             TurnOutcome{ToolTraces: []ToolTraceItem{}},
		}
		raw, _ := json.Marshal(map[string]any{"itemId": "cmd-1", "command": "echo hi", "cwd": "/tmp", "threadId": "t", "turnId": "u"})
		acc.handleCodexApprovalRequest(rpcEnvelope{ID: json.RawMessage(`1`), Method: "item/commandExecution/requestApproval", Params: raw})
		return out.String()
	}
	allow := &approvalTestSink{decision: PermissionAllowOnce}
	if resp := run(true, allow); !strings.Contains(resp, `"decision":"accept"`) || len(allow.prompts) != 1 || !allow.prompts[0].PerCommand {
		t.Fatalf("Codex 命令审批未按预期放行: resp=%s prompts=%+v", resp, allow.prompts)
	}
	deny := &approvalTestSink{decision: PermissionAllowOnce}
	if resp := run(false, deny); !strings.Contains(resp, `"decision":"decline"`) || len(deny.prompts) != 0 {
		t.Fatalf("关闭高级权限时 Codex 命令应直接拒绝: resp=%s prompts=%+v", resp, deny.prompts)
	}
}
