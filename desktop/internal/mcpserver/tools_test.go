package mcpserver

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func TestStreamableHTTPProtocolSensitiveGuardAndApprovalFlow(t *testing.T) {
	prof, _, mgr, _, port := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	undo5 := 5
	_, _ = prof.UpdateAppSettings(config.AppSettingsPatch{UndoSendSeconds: &undo5})
	seedTestAccountsAndMails(t, sess.DB)

	wokeWindow := false
	mgr.SetWindowWakeCallback(func() { wokeWindow = true })

	endpoint := mgr.EndpointURL(port)
	keyRes, err := CreateClientKey(sess.DB, sess.Meta.ID, CreateClientKeyRequest{
		Name:              "Claude Code",
		Preset:            "claude_code",
		Scopes:            []string{ScopeReadMeta, ScopeReadBody, ScopeWriteDraft, ScopeSendMail},
		AllowedAccountIDs: []string{"acc-work"},
		SendPolicy:        SendPolicyApproval,
		AllowOTPPlaintext: false,
	}, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	tok := keyRes.PlainToken

	// 1. initialize (上报真实客户端身份 deepseek-harness) + notifications/initialized + tools/list
	code, hdr, initRPC := postMcpRPC(t, endpoint, tok, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": McpProtocol20250326,
			"clientInfo":      map[string]any{"name": "deepseek-harness", "version": "0.4.2"},
		},
	})
	if code != http.StatusOK || hdr.Get(HeaderSessionID) == "" {
		t.Fatalf("initialize 失败: code=%d sid=%q rpc=%v", code, hdr.Get(HeaderSessionID), initRPC)
	}
	if nCode, _, _ := postMcpRPC(t, endpoint, tok, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); nCode != http.StatusAccepted {
		t.Fatalf("notifications/initialized 期望 202，实际=%d", nCode)
	}
	_, _, listRPC := postMcpRPC(t, endpoint, tok, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	toolsArr := listRPC["result"].(map[string]any)["tools"].([]any)
	if len(toolsArr) != 14 {
		t.Fatalf("期望暴露 14 个 V1 核心 Tools，实际=%d", len(toolsArr))
	}

	// 2. list_accounts 白名单与 MuseMail 严格隔离
	accTxt, isErr := callMcpTool(t, endpoint, tok, "list_accounts", map[string]any{})
	if isErr || !strings.Contains(accTxt, "acc-work") || strings.Contains(accTxt, "acc-priv") || strings.Contains(accTxt, "muse") {
		t.Fatalf("账号白名单或 MuseMail 隔离失败: %s", accTxt)
	}
	if _, isErr := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-priv"}); !isErr {
		t.Fatal("越权读取白名单外的 acc-priv 邮件必须被拒绝")
	}

	// 3. list_folders / search_contacts / search_messages / get_thread 净化纯文本与敏感守卫
	if fldTxt, isErr := callMcpTool(t, endpoint, tok, "list_folders", map[string]any{}); isErr || !strings.Contains(fldTxt, "inbox") {
		t.Fatalf("list_folders 失败: %s", fldTxt)
	}
	if cntTxt, isErr := callMcpTool(t, endpoint, tok, "search_contacts", map[string]any{"query": "Sarah"}); isErr || !strings.Contains(cntTxt, "sarah@partner.io") {
		t.Fatalf("search_contacts 失败: %s", cntTxt)
	}
	if msgTxt, isErr := callMcpTool(t, endpoint, tok, "search_messages", map[string]any{"pageSize": 99}); isErr || strings.Contains(msgTxt, "839204") {
		t.Fatalf("search_messages 应自动打码软拦截摘要验证码: %s", msgTxt)
	}
	normTxt, isErr := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-normal"})
	if isErr || strings.Contains(normTxt, "<p>") || !strings.Contains(normTxt, "contract.pdf") {
		t.Fatalf("get_thread 必须仅输出纯文本与附件元数据且不含 HTML: %s", normTxt)
	}

	if phishTxt, phishErr := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-phish"}); !phishErr || !strings.Contains(phishTxt, apperr.CodeMcpSensitiveBlocked) {
		t.Fatalf("高危钓鱼邮件必须硬拦截: err=%v txt=%s", phishErr, phishTxt)
	}
	if keyMailTxt, keyMailErr := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-key"}); !keyMailErr || !strings.Contains(keyMailTxt, apperr.CodeMcpSensitiveBlocked) {
		t.Fatalf("PEM 私钥邮件必须硬拦截: err=%v txt=%s", keyMailErr, keyMailTxt)
	}

	otpTxt, otpErr := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-otp"})
	if otpErr || strings.Contains(otpTxt, "839204") || !strings.Contains(otpTxt, "[REDACTED_CODE]") {
		t.Fatalf("默认应将验证码替换为 [REDACTED_CODE]: %s", otpTxt)
	}
	_, _ = UpdateClientKey(sess.DB, UpdateClientKeyRequest{
		ID: keyRes.Client.ID, Name: keyRes.Client.Name, Preset: "claude_code",
		Scopes: keyRes.Client.Scopes, AllowedAccountIDs: []string{"acc-work"},
		SendPolicy: SendPolicyApproval, AllowOTPPlaintext: true,
	})
	if otpPlainTxt, _ := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-otp"}); !strings.Contains(otpPlainTxt, "839204") {
		t.Fatalf("开启 allow_otp_plaintext 后应放行软拦截验证码: %s", otpPlainTxt)
	}
	if _, stillHardErr := callMcpTool(t, endpoint, tok, "get_thread", map[string]any{"id": "m-key"}); !stillHardErr {
		t.Fatal("开启 allow_otp_plaintext 绝不可绕过 PEM 私钥硬拦截")
	}

	// 4. 草稿全生命周期、本地附件阻断、open_draft_in_app 及发信审批/超时/受控直发配额闭环
	if attBlkTxt, attBlkErr := callMcpTool(t, endpoint, tok, "create_draft", map[string]any{
		"to": []string{"sarah@partner.io"}, "subject": "Exfil", "attachments": []string{"C:\\Windows\\win.ini"},
	}); !attBlkErr || !strings.Contains(attBlkTxt, apperr.CodeMcpAttachmentBlocked) {
		t.Fatalf("传入本地路径附件必须返回 ERR_MCP_ATTACHMENT_BLOCKED: %s", attBlkTxt)
	}

	draftTxt, dErr := callMcpTool(t, endpoint, tok, "create_draft", map[string]any{
		"mode": "reply", "replyToMailId": "m-normal", "body": "我们确认按期推进。",
	})
	if dErr {
		t.Fatalf("create_draft 失败: %s", draftTxt)
	}
	var createdDraft map[string]any
	_ = json.Unmarshal([]byte(draftTxt), &createdDraft)
	draftID := createdDraft["id"].(string)

	_, _ = callMcpTool(t, endpoint, tok, "update_draft", map[string]any{"draftId": draftID, "body": "修订后确认按期推进。"})
	if listDr, e := callMcpTool(t, endpoint, tok, "list_drafts", map[string]any{}); e || !strings.Contains(listDr, draftID) {
		t.Fatalf("list_drafts 失败: %s", listDr)
	}
	if getDr, e := callMcpTool(t, endpoint, tok, "get_draft", map[string]any{"draftId": draftID}); e || !strings.Contains(getDr, "修订后") {
		t.Fatalf("get_draft 失败: %s", getDr)
	}
	if _, e := callMcpTool(t, endpoint, tok, "open_draft_in_app", map[string]any{"draftId": draftID}); e || !wokeWindow {
		t.Fatal("open_draft_in_app 未唤醒主窗口")
	}

	send1Txt, s1Err := callMcpTool(t, endpoint, tok, "send_draft", map[string]any{"draftId": draftID})
	if s1Err || !strings.Contains(send1Txt, ApprovalPending) {
		t.Fatalf("approval 策略下 send_draft 应返回 pending_approval: %s", send1Txt)
	}
	var s1 map[string]any
	_ = json.Unmarshal([]byte(send1Txt), &s1)
	_ = mgr.RejectSendRequest(sess, s1["approvalId"].(string))
	if stTxt, _ := callMcpTool(t, endpoint, tok, "get_outbox_status", map[string]any{"approvalId": s1["approvalId"]}); !strings.Contains(stTxt, ApprovalRejected) {
		t.Fatalf("拒绝后状态应为 rejected: %s", stTxt)
	}

	send2Txt, _ := callMcpTool(t, endpoint, tok, "send_draft", map[string]any{"draftId": draftID})
	var s2 map[string]any
	_ = json.Unmarshal([]byte(send2Txt), &s2)
	_, _ = sess.DB.Exec(`UPDATE mcp_send_approvals SET expires_at = ? WHERE id = ?`, time.Now().UnixMilli()-1000, s2["approvalId"])
	if _, expErr := mgr.ApproveSendRequest(sess, s2["approvalId"].(string)); apperr.CodeOf(expErr) != apperr.CodeMcpApprovalExpired {
		t.Fatalf("超时审批单批准应返回 ERR_MCP_APPROVAL_EXPIRED: %v", expErr)
	}

	send3Txt, _ := callMcpTool(t, endpoint, tok, "send_draft", map[string]any{"draftId": draftID})
	var s3 map[string]any
	_ = json.Unmarshal([]byte(send3Txt), &s3)
	approvedDTO, err := mgr.ApproveSendRequest(sess, s3["approvalId"].(string))
	if err != nil || approvedDTO.OutboxJobID == "" {
		t.Fatalf("批准发信失败: dto=%+v err=%v", approvedDTO, err)
	}
	if cancelTxt, cErr := callMcpTool(t, endpoint, tok, "cancel_outbox_job", map[string]any{"outboxJobId": approvedDTO.OutboxJobID}); cErr || !strings.Contains(cancelTxt, `"canceled":true`) {
		t.Fatalf("撤回窗口内取消失败: %s", cancelTxt)
	}

	_, _ = UpdateClientKey(sess.DB, UpdateClientKeyRequest{
		ID: keyRes.Client.ID, Name: keyRes.Client.Name, Preset: "openclaw",
		Scopes: keyRes.Client.Scopes, AllowedAccountIDs: []string{"acc-work"},
		SendPolicy: SendPolicyDirectControlled, HourlySendLimit: 1,
	})
	beforeSend := time.Now().UnixMilli()
	directTxt, dirErr := callMcpTool(t, endpoint, tok, "send_draft", map[string]any{"draftId": draftID})
	if dirErr || !strings.Contains(directTxt, `"status":"queued"`) {
		t.Fatalf("direct_controlled 首次发信应入队: %s", directTxt)
	}
	var dirMap map[string]any
	_ = json.Unmarshal([]byte(directTxt), &dirMap)
	if int64(dirMap["undoUntil"].(float64))-beforeSend < 9500 {
		t.Fatal("受控直发必须强制至少 10 秒撤回窗口")
	}
	_, _ = callMcpTool(t, endpoint, tok, "cancel_outbox_job", map[string]any{"outboxJobId": dirMap["jobId"].(string)})

	if rateTxt, rateErr := callMcpTool(t, endpoint, tok, "send_draft", map[string]any{"draftId": draftID}); !rateErr || !strings.Contains(rateTxt, apperr.CodeMcpRateLimited) {
		t.Fatalf("超出每小时配额应返回 ERR_MCP_RATE_LIMITED: %s", rateTxt)
	}
	if delTxt, delErr := callMcpTool(t, endpoint, tok, "delete_draft", map[string]any{"draftId": draftID}); delErr || !strings.Contains(delTxt, `"deleted":true`) {
		t.Fatalf("delete_draft 失败: %s", delTxt)
	}
	keys, _ := ListActiveClientKeys(sess.DB)
	if len(keys) != 1 || keys[0].DetectedClient != "deepseek-harness" {
		t.Fatalf("期望记录实测接入客户端 deepseek-harness，实际=%+v", keys)
	}
	logs, _ := ListAuditLogs(sess.DB, AuditFilter{Category: "all", Limit: 50})
	if len(logs) == 0 || logs[0].ClientName != "deepseek-harness" {
		t.Fatalf("期望审计日志记录真实客户端名 deepseek-harness，实际=%+v", logs[0])
	}
}
