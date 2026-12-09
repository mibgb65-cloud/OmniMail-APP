package jmap

import (
	"encoding/hex"
	"net/http"
	"net/mail"
	"strings"
	"unicode"

	"omnimail/internal/apperr"
)

type Config struct {
	Email           string
	Username        string
	AuthMode        string
	Secret          string
	SessionURL      string
	CertFingerprint string
}

func ValidateConfig(cfg Config) error {
	address, err := mail.ParseAddress(cfg.Email)
	if err != nil || address.Address != cfg.Email || len(cfg.Email) > 254 || strings.ContainsFunc(cfg.Email, unicode.IsControl) {
		return apperr.New(apperr.CodeInvalidInput, "请输入有效的完整邮箱地址")
	}
	if cfg.AuthMode != "" && cfg.AuthMode != "token" && cfg.AuthMode != "basic" {
		return apperr.New(apperr.CodeInvalidInput, "不支持的 JMAP 鉴权方式")
	}
	user := cfg.Username
	if user == "" {
		user = cfg.Email
	}
	if len(user) > 512 || strings.ContainsFunc(user, unicode.IsControl) ||
		(cfg.AuthMode == "basic" && strings.Contains(user, ":")) {
		return apperr.New(apperr.CodeInvalidInput, "JMAP 用户名格式无效")
	}
	if len(cfg.Secret) == 0 || len(cfg.Secret) > 4096 || strings.ContainsFunc(cfg.Secret, unicode.IsControl) ||
		(cfg.AuthMode != "basic" && strings.ContainsFunc(cfg.Secret, unicode.IsSpace)) {
		return apperr.New(apperr.CodeInvalidInput, "JMAP 令牌或密码格式无效")
	}
	if cfg.CertFingerprint != "" {
		if !strings.HasPrefix(cfg.SessionURL, "https://") {
			return apperr.New(apperr.CodeInvalidInput, "使用证书指纹时请填写 HTTPS JMAP Session URL")
		}
		raw, err := hex.DecodeString(strings.ReplaceAll(strings.TrimSpace(cfg.CertFingerprint), ":", ""))
		if err != nil || len(raw) != 32 {
			return apperr.New(apperr.CodeInvalidInput, "JMAP 证书指纹必须是 SHA-256 十六进制值")
		}
	}
	if cfg.SessionURL != "" {
		_, err = parseEndpoint(cfg.SessionURL)
	}
	return err
}

func setAuth(req *http.Request, cfg Config) {
	if cfg.AuthMode == "basic" {
		username := cfg.Username
		if username == "" {
			username = cfg.Email
		}
		req.SetBasicAuth(username, cfg.Secret)
		return
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Secret)
}
