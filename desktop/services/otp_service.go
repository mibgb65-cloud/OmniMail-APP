package services

import (
	"context"
	"encoding/json"
	"regexp"
	"sync"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/otp"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

type OtpService struct {
	mu       sync.Mutex
	mail     *MailService
	copyText func(string) bool
}

func NewOtpService(mail *MailService, copyText func(string) bool) *OtpService {
	return &OtpService{mail: mail, copyText: copyText}
}

type SaveOtpConfigRequest struct {
	config.OtpSettingsPatch
	APIToken string `json:"apiToken,omitempty"`
}

var otpTokenPattern = regexp.MustCompile(`^[A-Za-z0-9._~+\-/=]{1,512}$`)

func (s *OtpService) SaveOtpConfig(req SaveOtpConfigRequest) (config.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, settings, err := s.resolveConfig(req)
	if err != nil {
		return config.AppSettings{}, err
	}
	key := settings.OtpTokenKey()
	if req.APIToken != "" {
		if key == "" || settings.OtpEngine != config.OtpEngineClairic {
			return config.AppSettings{}, apperr.New(apperr.CodeOtpNotConfigured, "请先填写 Clairic 网关或 Cloudflare Account ID")
		}
		if sess.Vault == nil || sess.Vault.SetProtected(key, req.APIToken) != nil {
			return config.AppSettings{}, apperr.New(apperr.CodeInternal, "无法写入当前空间的加密凭据盒")
		}
	}
	return s.mail.mgr.UpdateSessionSettings(sess, config.AppSettingsPatch{OtpSettingsPatch: req.OtpSettingsPatch})
}

func (s *OtpService) ClearOtpToken() (config.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.mail.mgr.ActiveSession()
	if err != nil {
		return config.AppSettings{}, err
	}
	if sess.Vault != nil && sess.Vault.DeletePrefix(config.OtpVaultTokenKey) != nil {
		return config.AppSettings{}, apperr.New(apperr.CodeInternal, "无法清除当前空间的验证码服务令牌")
	}
	return s.mail.mgr.UpdateSessionSettings(sess, config.AppSettingsPatch{})
}

func (s *OtpService) TestOtpConnection(ctx context.Context, req SaveOtpConfigRequest) (otp.TestResult, error) {
	sess, cfg, err := s.resolveConfig(req)
	if err != nil {
		return otp.TestResult{}, err
	}
	token := req.APIToken
	if token == "" {
		token = sess.OtpToken(cfg)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	return otp.TestConnection(ctx, cfg, token)
}

func (s *OtpService) resolveConfig(req SaveOtpConfigRequest) (*profilemgr.Session, config.OtpSettings, error) {
	if err := config.ValidateOtpSettingsPatch(req.OtpSettingsPatch); err != nil {
		return nil, config.OtpSettings{}, err
	}
	if req.APIToken != "" && !otpTokenPattern.MatchString(req.APIToken) {
		return nil, config.OtpSettings{}, apperr.New(apperr.CodeInvalidInput, "Workers AI 令牌格式无效")
	}
	sess, err := s.mail.mgr.ActiveSession()
	if err != nil {
		return nil, config.OtpSettings{}, err
	}
	settings := config.ApplySettingsPatch(config.LoadProfileSettings(sess.ProfileDir), config.AppSettingsPatch{OtpSettingsPatch: req.OtpSettingsPatch})
	return sess, settings.OtpSettings, nil
}

type CopyOtpResult struct {
	MarkedRead bool `json:"markedRead"`
}

func (s *OtpService) CopyOtpCode(target events.OpenMailIntent) (CopyOtpResult, error) {
	sess, err := s.mail.notificationSession(target)
	if err != nil {
		return CopyOtpResult{}, err
	}
	cfg := config.LoadProfileSettings(sess.ProfileDir)
	var raw string
	var code otp.MailOtpDTO
	if !cfg.OtpExtractEnabled ||
		sess.DB.QueryRowContext(sess.Ctx, `SELECT otp_json FROM messages WHERE id=? AND account_id=? AND folder NOT IN ('trash','spam')`, target.MailID, target.AccountID).Scan(&raw) != nil ||
		json.Unmarshal([]byte(raw), &code) != nil || !code.Valid() || time.Now().UnixMilli() >= code.ExpiresAtUnixMs || sess.Ctx.Err() != nil {
		return CopyOtpResult{}, apperr.New(apperr.CodeNotFound, "验证码已过期或不可用")
	}
	if s.copyText == nil || !s.copyText(code.Code) {
		return CopyOtpResult{}, apperr.New(apperr.CodeInternal, "无法写入系统剪贴板")
	}
	if !cfg.OtpMarkReadOnCopy {
		return CopyOtpResult{}, nil
	}
	accs, err := syncer.MarkReadLocalAndQueue(sess.DB, []string{target.MailID}, true)
	if err != nil {
		return CopyOtpResult{}, nil // 已复制，不能把已读回写失败当成复制失败。
	}
	if sess.Ctx.Err() == nil {
		s.mail.kickSyncAndEmitDelta(sess, accs, []string{target.MailID}, nil)
	}
	return CopyOtpResult{MarkedRead: true}, nil
}
