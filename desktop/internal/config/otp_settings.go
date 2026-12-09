package config

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"omnimail/internal/apperr"
)

const (
	OtpEngineClairic = "clairic"
	OtpEngineLocal   = "local"
	OtpVaultTokenKey = "otp:cloudflare:api_token"
)

type OtpSettings struct {
	OtpExtractEnabled        bool   `json:"otpExtractEnabled"`
	OtpEngine                string `json:"otpEngine"`
	OtpCloudflareAccountID   string `json:"otpCloudflareAccountId"`
	OtpCloudflareEndpoint    string `json:"otpCloudflareEndpoint"`
	OtpCloudflareTokenMasked string `json:"otpCloudflareTokenMasked"`
	OtpShowCodeInSystemToast bool   `json:"otpShowCodeInSystemToast"`
	OtpAutoCopyToClipboard   bool   `json:"otpAutoCopyToClipboard"`
	OtpMarkReadOnCopy        bool   `json:"otpMarkReadOnCopy"`
}

type OtpSettingsPatch struct {
	OtpExtractEnabled        *bool   `json:"otpExtractEnabled,omitempty"`
	OtpEngine                *string `json:"otpEngine,omitempty"`
	OtpCloudflareAccountID   *string `json:"otpCloudflareAccountId,omitempty"`
	OtpCloudflareEndpoint    *string `json:"otpCloudflareEndpoint,omitempty"`
	OtpShowCodeInSystemToast *bool   `json:"otpShowCodeInSystemToast,omitempty"`
	OtpAutoCopyToClipboard   *bool   `json:"otpAutoCopyToClipboard,omitempty"`
	OtpMarkReadOnCopy        *bool   `json:"otpMarkReadOnCopy,omitempty"`
}

var otpAccountID = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)

func NormalizeOtpEndpoint(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err == nil && len(raw) <= 2048 && !strings.ContainsAny(raw, `?#\`) &&
		strings.IndexFunc(raw, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) < 0 &&
		strings.IndexFunc(u.Path, unicode.IsControl) < 0 &&
		u.Hostname() != "" && u.User == nil && u.Opaque == "" &&
		(u.Scheme == "http" || u.Scheme == "https") {
		if port := u.Port(); port != "" {
			if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
				return "", invalidOtpEndpoint()
			}
		}
		u.Host = strings.ToLower(u.Host)
		return u.String(), nil
	}
	return "", invalidOtpEndpoint()
}

func invalidOtpEndpoint() error {
	return apperr.New(apperr.CodeInvalidInput, "请输入有效的 HTTP(S) 网关地址，不得含凭据、查询参数或锚点")
}

func ValidateOtpSettingsPatch(p OtpSettingsPatch) error {
	if p.OtpEngine != nil && *p.OtpEngine != OtpEngineClairic && *p.OtpEngine != OtpEngineLocal {
		return apperr.New(apperr.CodeInvalidInput, "验证码提取引擎无效")
	}
	if p.OtpCloudflareAccountID != nil && *p.OtpCloudflareAccountID != "" && !otpAccountID.MatchString(*p.OtpCloudflareAccountID) {
		return apperr.New(apperr.CodeInvalidInput, "Cloudflare Account ID 应为 32 位十六进制字符")
	}
	if p.OtpCloudflareEndpoint != nil {
		_, err := NormalizeOtpEndpoint(*p.OtpCloudflareEndpoint)
		return err
	}
	return nil
}

func (s *OtpSettings) apply(p OtpSettingsPatch) {
	assignOtp(&s.OtpExtractEnabled, p.OtpExtractEnabled)
	assignOtp(&s.OtpEngine, p.OtpEngine)
	assignOtp(&s.OtpCloudflareAccountID, p.OtpCloudflareAccountID)
	assignOtp(&s.OtpCloudflareEndpoint, p.OtpCloudflareEndpoint)
	assignOtp(&s.OtpShowCodeInSystemToast, p.OtpShowCodeInSystemToast)
	assignOtp(&s.OtpAutoCopyToClipboard, p.OtpAutoCopyToClipboard)
	assignOtp(&s.OtpMarkReadOnCopy, p.OtpMarkReadOnCopy)
	s.OtpCloudflareEndpoint, _ = NormalizeOtpEndpoint(s.OtpCloudflareEndpoint)
	s.OtpCloudflareAccountID = strings.ToLower(s.OtpCloudflareAccountID)
}

func assignOtp[T any](dst, src *T) {
	if src != nil {
		*dst = *src
	}
}

func normalizeStoredOtpSettings(s *AppSettings) {
	s.OtpCloudflareTokenMasked = ""
	p := OtpSettingsPatch{OtpEngine: &s.OtpEngine, OtpCloudflareAccountID: &s.OtpCloudflareAccountID, OtpCloudflareEndpoint: &s.OtpCloudflareEndpoint}
	if ValidateOtpSettingsPatch(p) != nil {
		// 手动改坏配置时不改投默认云端，保留本地提取。
		s.OtpEngine, s.OtpCloudflareAccountID, s.OtpCloudflareEndpoint = OtpEngineLocal, "", ""
	}
	s.OtpSettings.apply(OtpSettingsPatch{})
}

func (s OtpSettings) ClairicURL() string {
	endpoint, err := NormalizeOtpEndpoint(s.OtpCloudflareEndpoint)
	if err != nil || endpoint != "" {
		return endpoint
	}
	if !otpAccountID.MatchString(s.OtpCloudflareAccountID) {
		return ""
	}
	return "https://api.cloudflare.com/client/v4/accounts/" + strings.ToLower(s.OtpCloudflareAccountID) + "/ai/run/@cf/cloudflare/clairic"
}

func (s OtpSettings) OtpTokenKey() string {
	if endpoint := s.ClairicURL(); endpoint != "" {
		// 更换网关或账户时不可把原有令牌发给新目标。
		return fmt.Sprintf("%s:%x", OtpVaultTokenKey, sha256.Sum256([]byte(endpoint+"\n"+strings.ToLower(s.OtpCloudflareAccountID))))
	}
	return ""
}
