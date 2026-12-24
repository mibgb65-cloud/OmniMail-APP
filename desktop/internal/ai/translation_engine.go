package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

type translationBatchFunc func(context.Context, string, string, []string) (string, []string, error)
type translationSingleFunc func(context.Context, string, string, string) (string, string, error)

type translationEngine struct {
	provider          string
	chunkWorkers      int
	redactBeforeSplit bool
	singleTimeout     time.Duration
	batch             translationBatchFunc
	single            translationSingleFunc
}

func resolveSingleTimeout(sec int, minSec int) time.Duration {
	if sec <= 0 {
		sec = 30
	}
	if sec < minSec {
		sec = minSec
	}
	return time.Duration(sec) * time.Second
}

func mailTranslationEngine(sess *profilemgr.Session, settings config.AppSettings) (translationEngine, error) {
	if !settings.TranslationEnabled {
		return translationEngine{}, apperr.New(apperr.CodeAiDisabled, "邮件翻译已停用，请前往翻译设置开启")
	}
	switch settings.TranslationProvider {
	case config.TranslationProviderFree:
		endpoint, err := freeTranslationEndpoint(settings.TranslationEndpoint)
		if err != nil {
			return translationEngine{}, err
		}
		timeout := resolveSingleTimeout(settings.TranslationTimeoutSec, 5)
		return translationEngine{
			provider:      config.TranslationProviderFree,
			singleTimeout: timeout,
			batch:         freeTranslationBatch(endpoint, timeout),
			single:        freeTranslationSingle(endpoint, timeout),
		}, nil
	case config.TranslationProviderGoogle, config.TranslationProviderMyMemory, config.TranslationProviderLibre:
		return textTranslationEngine(settings)
	case config.TranslationProviderAI:
		if !settings.AiEnabled {
			return translationEngine{}, apperr.New(apperr.CodeAiDisabled, "请先在 AI 助手设置中启用并配置模型，或切换翻译引擎")
		}
		cfg := resolveProviderConfig(sess, settings)
		timeout := resolveSingleTimeout(settings.TranslationTimeoutSec, 45)
		return translationEngine{
			provider:          config.TranslationProviderAI,
			redactBeforeSplit: requiresPromptRedaction(cfg.Provider, cfg.BaseURL),
			singleTimeout:     timeout,
			batch: func(ctx context.Context, source, target string, segments []string) (string, []string, error) {
				return translateTextBatchWithTimeout(ctx, cfg, timeout, source, target, segments)
			},
			single: func(ctx context.Context, source, target, segment string) (string, string, error) {
				return translateTextSingle(ctx, cfg, timeout, source, target, segment)
			},
		}, nil
	default:
		return translationEngine{}, apperr.New(apperr.CodeInvalidInput, "未配置有效的翻译引擎")
	}
}

func (g *Gateway) TestTranslationConnection(ctx context.Context, sess *profilemgr.Session) (TestResult, error) {
	start := time.Now()
	settings := config.LoadProfileSettings(sess.ProfileDir)
	engine, err := mailTranslationEngine(sess, settings)
	if err != nil {
		return TestResult{}, err
	}
	testCtx, cancel := context.WithTimeout(ctx, 64*time.Second)
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	defer cancel()
	_, _, err = engine.batch(testCtx, "en", "zh-CN", []string{"Hello, world."})
	ms := time.Since(start).Milliseconds()
	if err != nil {
		msg := "连接翻译服务失败，请检查网络或服务地址后重试"
		var appErr *apperr.AppError
		var pe *ProviderError
		if errors.As(err, &appErr) && strings.TrimSpace(appErr.Message) != "" {
			msg = appErr.Message
		} else if errors.As(err, &pe) && strings.TrimSpace(pe.Message) != "" {
			msg = pe.Message
		} else if errors.Is(err, context.DeadlineExceeded) {
			msg = "连接翻译服务超时，请检查网络或服务地址后重试"
		}
		return TestResult{Status: "error", LatencyMs: ms, Message: msg}, nil
	}
	return TestResult{OK: true, Status: "idle", LatencyMs: ms, Message: fmt.Sprintf("连接成功（耗时 %d 毫秒）", ms)}, nil
}
