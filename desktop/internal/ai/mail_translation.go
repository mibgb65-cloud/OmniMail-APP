package ai

import (
	"context"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

type TranslateMailRequest struct {
	ProfileID              string `json:"profileId"`
	MailID                 string `json:"mailId"`
	RequestID              string `json:"requestId"`
	Provider               string `json:"provider,omitempty"`
	Source                 string `json:"source"`
	Target                 string `json:"target"`
	IncludeSubject         bool   `json:"includeSubject"`
	ConsentConfirmed       bool   `json:"consentConfirmed"`
	AllowSensitiveOverride bool   `json:"allowSensitiveOverride,omitempty"`
	Resume                 bool   `json:"resume,omitempty"`
	ForceRefresh           bool   `json:"forceRefresh,omitempty"`
}

type MailTranslation struct {
	ProfileID         string            `json:"profileId"`
	MailID            string            `json:"mailId"`
	RequestID         string            `json:"requestId"`
	Source            string            `json:"source"`
	Target            string            `json:"target"`
	Subject           string            `json:"subject"`
	Segments          map[string]string `json:"segments"`
	CompletedBatches  int               `json:"completedBatches"`
	TotalBatches      int               `json:"totalBatches"`
	FailureMessage    string            `json:"failureMessage,omitempty"`
	CompletedSegments int               `json:"completedSegments"`
	TotalSegments     int               `json:"totalSegments"`
	FailedSegments    int               `json:"failedSegments,omitempty"`
	Cached            bool              `json:"cached,omitempty"`
}

var translationRequestID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

var translationLanguages = map[string]string{
	"zh-CN": "简体中文", "zh-TW": "繁体中文", "en": "英语", "ja": "日语", "ko": "韩语",
	"fr": "法语", "de": "德语", "es": "西班牙语", "pt": "葡萄牙语", "ru": "俄语",
	"it": "意大利语", "ar": "阿拉伯语",
}

func (g *Gateway) TranslateMail(callCtx context.Context, sess *profilemgr.Session, req TranslateMailRequest) (MailTranslation, error) {
	if req.ProfileID != sess.Meta.ID {
		return MailTranslation{}, apperr.New(apperr.CodeInvalidInput, "工作空间已切换，请重新选择邮件")
	}
	if !translationRequestID.MatchString(req.RequestID) {
		return MailTranslation{}, apperr.New(apperr.CodeInvalidInput, "翻译请求标识无效，请重试")
	}
	req.MailID = strings.TrimSpace(req.MailID)
	if req.MailID == "" || len(req.MailID) > 512 || translationLanguages[req.Target] == "" ||
		(req.Source != "auto" && translationLanguages[req.Source] == "") || req.Source == req.Target {
		return MailTranslation{}, apperr.New(apperr.CodeInvalidInput, "邮件或语言设置无效，请检查原文语言和目标语言")
	}
	if !req.ConsentConfirmed {
		return MailTranslation{}, apperr.New(apperr.CodeAiConsentRequired, "请确认允许将邮件文字发送给当前翻译引擎")
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	if req.Provider != "" && req.Provider != settings.TranslationProvider {
		return MailTranslation{}, apperr.New(apperr.CodeInvalidInput, "翻译引擎已切换，请重新确认")
	}
	engine, err := mailTranslationEngine(sess, settings)
	if err != nil {
		return MailTranslation{}, err
	}
	ctx, cancel := context.WithCancel(sess.Ctx)
	if !g.registerCancel(req.RequestID, cancel) {
		cancel()
		return MailTranslation{}, apperr.New(apperr.CodeInvalidInput, "该翻译任务正在运行，请稍候")
	}
	defer g.finishRequest(req.RequestID)
	stop := context.AfterFunc(callCtx, cancel)
	defer stop()
	if err := callCtx.Err(); err != nil {
		return MailTranslation{}, err
	}
	key := translationCacheKey{req.MailID, req.Target, settings.TranslationProvider, translationEngineKey(settings), req.IncludeSubject}
	// 不允许同一检查点上的重翻与续翻交错覆盖。
	lock := struct {
		profile string
		key     translationCacheKey
	}{sess.ProfileDir, key}
	if _, busy := g.translating.LoadOrStore(lock, true); busy {
		return MailTranslation{}, apperr.New(apperr.CodeInvalidInput, "该邮件正在翻译，请稍候")
	}
	defer g.translating.Delete(lock)
	input, err := prepareMailTranslation(ctx, sess.DB, key, req.AllowSensitiveOverride)
	if err != nil {
		return MailTranslation{}, err
	}
	return g.translatePending(ctx, sess.DB, key, input, req, engine)
}

func isEastAsianScript(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}

func canTranslateText(text string) bool {
	if !strings.ContainsAny(text, " \t\r\n") {
		if strings.Contains(text, "@") || strings.Contains(text, "://") || strings.HasPrefix(text, "www.") {
			return false
		}
		// 过滤无空白的超长哈希、追踪参数、Base64/JWT 等非自然语言噪声串（保留正常中日韩长句）。
		if utf8.RuneCountInString(text) > 120 && !strings.ContainsFunc(text, isEastAsianScript) {
			return false
		}
	}
	return strings.ContainsFunc(text, unicode.IsLetter)
}
