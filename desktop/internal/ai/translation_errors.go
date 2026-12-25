package ai

import (
	"context"
	"errors"
	"strings"

	"omnimail/internal/apperr"
)

type translationErrorFlag uint8

const (
	flagSplittable translationErrorFlag = 1 << iota
	flagTruncated
	flagSingleTimeout
	flagRateLimited
	flagFatalEngine
)

type taggedTranslationError struct {
	err   error
	flags translationErrorFlag
}

func (e *taggedTranslationError) Error() string { return e.err.Error() }
func (e *taggedTranslationError) Unwrap() error { return e.err }

func tagTranslationErr(err error, flags translationErrorFlag) error {
	if err == nil {
		return nil
	}
	var existing *taggedTranslationError
	if errors.As(err, &existing) {
		return &taggedTranslationError{err: err, flags: existing.flags | flags}
	}
	return &taggedTranslationError{err: err, flags: flags}
}

func hasTranslationFlag(err error, flag translationErrorFlag) bool {
	var t *taggedTranslationError
	for err != nil {
		if errors.As(err, &t) {
			if t.flags&flag != 0 {
				return true
			}
			err = t.err
			continue
		}
		err = errors.Unwrap(err)
	}
	return false
}

func markSplittable(err error) error { return tagTranslationErr(err, flagSplittable) }
func markTruncated(err error) error  { return tagTranslationErr(err, flagSplittable|flagTruncated) }
func markSingleTimeout(err error) error {
	return tagTranslationErr(err, flagSplittable|flagSingleTimeout)
}
func markRateLimited(err error) error { return tagTranslationErr(err, flagRateLimited|flagFatalEngine) }
func markFatalEngine(err error) error { return tagTranslationErr(err, flagFatalEngine) }

func isSplittableError(err error) bool {
	return hasTranslationFlag(err, flagSplittable)
}

func isTruncatedOrSingleTimeout(err error) bool {
	return hasTranslationFlag(err, flagTruncated) || hasTranslationFlag(err, flagSingleTimeout)
}

func isRateLimitedError(err error) bool {
	if hasTranslationFlag(err, flagRateLimited) {
		return true
	}
	var pe *ProviderError
	return errors.As(err, &pe) && pe.RunStatus == "quota-exceeded"
}

// isFatalTranslationError 区分全局/引擎级致命故障（断网、鉴权、404、持续限流/5xx、看门狗/取消）与可隔离单条失败。
func isFatalTranslationError(err error, taskCtx context.Context) bool {
	if err == nil {
		return false
	}
	if taskCtx != nil && taskCtx.Err() != nil {
		return true
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	if hasTranslationFlag(err, flagFatalEngine) {
		return true
	}
	var pe *ProviderError
	if errors.As(err, &pe) {
		switch pe.RunStatus {
		case "invalid-key", "quota-exceeded":
			return true
		case "unavailable":
			return !hasTranslationFlag(err, flagSingleTimeout)
		}
		if strings.Contains(pe.Message, "HTTP 400") || strings.Contains(pe.Message, "HTTP 404") {
			return true
		}
	}
	code := apperr.CodeOf(err)
	return code == apperr.CodeAiDisabled || code == apperr.CodeInvalidInput ||
		code == apperr.CodeAiSensitiveBlocked || code == apperr.CodeAiSensitiveSoftBlocked
}

func stripTranslationHint(reason string) string {
	clean := strings.TrimSpace(reason)
	clean = strings.TrimSuffix(clean, "。"+translationSettingsHint)
	return strings.TrimRight(clean, "。")
}

func ensureTranslationServiceFailure(reason string) error {
	clean := stripTranslationHint(reason)
	if clean == "" {
		clean = "翻译服务未能完成此批请求"
	}
	return translationServiceFailure(clean)
}

func extractTranslationFailureMessage(err error) string {
	if err == nil {
		return ""
	}
	var appErr *apperr.AppError
	if errors.As(err, &appErr) && strings.TrimSpace(appErr.Message) != "" {
		return appErr.Message
	}
	var pe *ProviderError
	if errors.As(err, &pe) && strings.TrimSpace(pe.Message) != "" {
		return pe.Message
	}
	return "翻译服务未能完成此批请求"
}
