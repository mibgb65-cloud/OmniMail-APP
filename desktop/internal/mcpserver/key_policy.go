package mcpserver

import (
	"database/sql"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

var validPresets = map[string]bool{
	"claude_code": true, "deepseek": true, "codex": true, "cursor": true, "openclaw": true, "generic": true,
}

func normalizeKeyRequest(db *sql.DB, req *CreateClientKeyRequest, retainDirect bool) error {
	req.Name = strings.TrimSpace(req.Name)
	if !validInputText(req.Name, 256) || req.Name == "" || utf8.RuneCountInString(req.Name) > 64 {
		return apperr.New(apperr.CodeInvalidInput, "请输入 1 至 64 个字符的客户端名称")
	}
	if req.Transport != TransportMCP && req.Transport != TransportAPI {
		return apperr.New(apperr.CodeInvalidInput, "请选择 MCP 或 HTTP API 接入方式")
	}
	if !validPresets[req.Preset] || req.Transport == TransportAPI {
		req.Preset = "generic"
	}
	if err := validateKeyAccounts(db, req.AllAccounts, req.AllowedAccountIDs); err != nil {
		return err
	}
	req.AllowedAccountIDs = append([]string{}, req.AllowedAccountIDs...)
	if len(req.Scopes) == 0 {
		req.Scopes = []string{ScopeReadMeta}
	}
	seen := make(map[string]bool, 6)
	for _, scope := range req.Scopes {
		if seen[scope] || !allowedKeyScope(req, scope) {
			return apperr.New(apperr.CodeInvalidInput, "密钥权限与接入方式或邮箱范围不匹配")
		}
		seen[scope] = true
	}
	if seen[ScopeReadAttachments] && !seen[ScopeReadBody] {
		return apperr.New(apperr.CodeInvalidInput, "读取附件内容需要同时授权邮件正文")
	}
	if !seen[ScopeSendMail] {
		if req.SendPolicy != "" && req.SendPolicy != SendPolicyDisabled {
			return apperr.New(apperr.CodeInvalidInput, "必须先授予发件权限才能设置发件策略")
		}
		req.SendPolicy = SendPolicyDisabled
	} else if req.SendPolicy != SendPolicyApproval &&
		!(retainDirect && req.SendPolicy == SendPolicyDirectControlled) {
		return apperr.New(apperr.CodeInvalidInput, "发件必须使用桌面审批")
	}
	if req.AllowOTPPlaintext && (req.Transport == TransportAPI || !seen[ScopeReadBody]) {
		return apperr.New(apperr.CodeInvalidInput, "仅具备邮件正文读取权限的 MCP 密钥可开启返回验证码明文")
	}
	if req.HourlySendLimit <= 0 {
		req.HourlySendLimit = 10
	}
	req.HourlySendLimit = min(60, req.HourlySendLimit)
	return nil
}

func allowedKeyScope(req *CreateClientKeyRequest, scope string) bool {
	switch scope {
	case ScopeReadMeta, ScopeReadBody:
		return true
	case ScopeReadContacts, ScopeReadKnowledge, ScopeReadBusiness, ScopeManageSettings:
		return req.Transport == TransportMCP && req.AllAccounts
	case ScopeReadAttachments, ScopeWriteDraft, ScopeSendMail, ScopeReadFolders, ScopeUIControl, ScopeReadCalendar, ScopeWriteCalendar, ScopeProposeAutomation, ScopeRunAutomation, ScopeManageMail:
		return req.Transport == TransportMCP
	default:
		return false
	}
}

func validateKeyAccounts(db *sql.DB, all bool, ids []string) error {
	if (all && len(ids) != 0) || (!all && len(ids) == 0) || len(ids) > 256 {
		return apperr.New(apperr.CodeInvalidInput, "请选择指定邮箱（最多 256 个）或显式选择全部邮箱")
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id == "" || id != strings.TrimSpace(id) || !validInputText(id, 128) || seen[id] {
			return apperr.New(apperr.CodeInvalidInput, "存在无效或重复的邮箱账户")
		}
		seen[id] = true
		var email, provider string
		err := db.QueryRow(`SELECT email, provider FROM accounts WHERE id=?`, id).Scan(&email, &provider)
		if err == sql.ErrNoRows || (err == nil && !isRegularMailAccount(provider, email)) {
			return apperr.New(apperr.CodeInvalidInput, "存在不属于当前工作空间或不支持外部访问的邮箱账户")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func isRegularMailAccount(provider, email string) bool {
	prov := strings.ToLower(strings.TrimSpace(provider))
	return prov != "muse" && prov != "musemail" && !strings.HasSuffix(strings.ToLower(email), "@muse.ai")
}

func validInputText(value string, maxBytes int) bool {
	return len(value) <= maxBytes && utf8.ValidString(value) && strings.IndexFunc(value, unicode.IsControl) < 0
}
