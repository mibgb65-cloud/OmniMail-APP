package apperr

import (
	"errors"
	"fmt"
	"strings"
)

const (
	CodePinRequired            = "ERR_PIN_REQUIRED"
	CodePinInvalid             = "ERR_PIN_INVALID"
	CodeAuthExpired            = "ERR_AUTH_EXPIRED"
	CodeIdentityLocked         = "ERR_IDENTITY_LOCKED"
	CodeUndoWindowExpired      = "ERR_UNDO_WINDOW_EXPIRED"
	CodeDraftRestoreFailed     = "ERR_DRAFT_RESTORE_FAILED"
	CodeAiDisabled             = "ERR_AI_DISABLED"
	CodeOtpNotConfigured       = "ERR_OTP_NOT_CONFIGURED"
	CodeOtpProviderFailed      = "ERR_OTP_PROVIDER_FAILED"
	CodeAiConsentRequired      = "ERR_AI_CONSENT_REQUIRED"
	CodeAiSensitiveBlocked     = "ERR_AI_SENSITIVE_BLOCKED"
	CodeAiSensitiveSoftBlocked = "ERR_AI_SENSITIVE_SOFT_BLOCKED"
	CodeTranslationFailed      = "ERR_TRANSLATION_FAILED"
	CodeNetworkOffline         = "ERR_NETWORK_OFFLINE"
	CodeDiskFull               = "ERR_DISK_FULL"
	CodeInvalidInput           = "ERR_INVALID_INPUT"
	CodeNotFound               = "ERR_NOT_FOUND"
	CodeConnFailed             = "ERR_CONN_FAILED"
	CodeProxyUnreachable       = "ERR_PROXY_UNREACHABLE"
	CodeOAuthMailboxRequired   = "ERR_OAUTH_MAILBOX_REQUIRED"
	CodeSMTPAuthDisabled       = "ERR_SMTP_AUTH_DISABLED"
	CodeReceiveOnly            = "ERR_RECEIVE_ONLY"
	CodeDeliveryUnconfirmed    = "ERR_DELIVERY_UNCONFIRMED"
	CodeCertUntrusted          = "ERR_CERT_UNTRUSTED"
	CodeInternal               = "ERR_INTERNAL"
	CodeJMAPDiscoveryFailed    = "ERR_JMAP_DISCOVERY_FAILED"
	CodeJMAPCapabilityMissing  = "ERR_JMAP_CAPABILITY_MISSING"
	CodeJMAPStateExpired       = "ERR_JMAP_STATE_EXPIRED"

	CodeMuseNotLoggedIn     = "ERR_MUSE_NOT_LOGGED_IN"
	CodeMuseAuthExpired     = "ERR_MUSE_AUTH_EXPIRED"
	CodeMuseNotEnabled      = "ERR_MUSE_NOT_ENABLED"
	CodeMuseIdentityChanged = "ERR_MUSE_IDENTITY_CHANGED"
	CodeMuseGatewayTimeout  = "ERR_MUSE_GATEWAY_TIMEOUT"
	CodeMuseGatewayFailed   = "ERR_MUSE_GATEWAY_FAILED"
	CodeMuseUnsupported     = "ERR_MUSE_UNSUPPORTED"
	CodeMuseCancelled       = "ERR_MUSE_CANCELLED"

	CodeWBAuthRequired       = "ERR_WB_AUTH_REQUIRED"
	CodeWBAuthTimeout        = "ERR_WB_AUTH_TIMEOUT"
	CodeWBNotBound           = "ERR_WB_NOT_BOUND"
	CodeWBSuspended          = "ERR_WB_SUSPENDED"
	CodeWBQuotaExceeded      = "ERR_WB_QUOTA_EXCEEDED"
	CodeWBRateLimited        = "ERR_WB_RATE_LIMITED"
	CodeWBAttachmentTooLarge = "ERR_WB_ATTACHMENT_TOO_LARGE"
	CodeWBGatewayFailed      = "ERR_WB_GATEWAY_FAILED"
	CodeWBCancelled          = "ERR_WB_CANCELLED"

	CodeMcpDisabled          = "ERR_MCP_DISABLED"
	CodeMcpPaused            = "ERR_MCP_PAUSED"
	CodeMcpUnauthorized      = "ERR_MCP_UNAUTHORIZED"
	CodeMcpForbidden         = "ERR_MCP_FORBIDDEN"
	CodeMcpProfileLocked     = "ERR_MCP_PROFILE_LOCKED"
	CodeMcpProfileInactive   = "ERR_MCP_PROFILE_INACTIVE"
	CodeMcpSensitiveBlocked  = "ERR_MCP_SENSITIVE_BLOCKED"
	CodeMcpRateLimited       = "ERR_MCP_RATE_LIMITED"
	CodeMcpPortInUse         = "ERR_MCP_PORT_IN_USE"
	CodeMcpApprovalExpired   = "ERR_MCP_APPROVAL_EXPIRED"
	CodeMcpAttachmentBlocked = "ERR_MCP_ATTACHMENT_BLOCKED"
)

// AppError 统一格式化为 "[ERR_CODE] 中文人类可读提示"，方便前端精准识别错误码。
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Cause   error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Code == "" {
		return e.Message
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Cause
}

func New(code, message string) error {
	return &AppError{Code: code, Message: message}
}

func Wrap(code, message string, cause error) error {
	return &AppError{Code: code, Message: message, Cause: cause}
}

func CodeOf(err error) string {
	if err == nil {
		return ""
	}
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	msg := err.Error()
	if strings.HasPrefix(msg, "[ERR_") {
		if idx := strings.IndexByte(msg, ']'); idx > 1 {
			return msg[1:idx]
		}
	}
	return ""
}

func MessageOf(err error, fallback string) string {
	if err == nil {
		return fallback
	}
	var ae *AppError
	if errors.As(err, &ae) && strings.TrimSpace(ae.Message) != "" {
		return ae.Message
	}
	return fallback
}
