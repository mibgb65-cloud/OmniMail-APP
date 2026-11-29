package ai

import (
	"context"
	"maps"
	"sync/atomic"
	"unicode/utf8"
)

type rateControl struct {
	allowDowngrade bool
	serial         atomic.Bool
	sem            chan struct{}
}

func newRateControl(allowDowngrade bool) *rateControl {
	return &rateControl{
		allowDowngrade: allowDowngrade,
		sem:            make(chan struct{}, 1),
	}
}

func (rc *rateControl) acquire(ctx context.Context) bool {
	select {
	case rc.sem <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (rc *rateControl) release() { <-rc.sem }

func (rc *rateControl) wrapEngine(engine translationEngine) translationEngine {
	return translationEngine{
		provider:      engine.provider,
		singleTimeout: engine.singleTimeout,
		batch: func(ctx context.Context, source, target string, segments []string) (string, []string, error) {
			wasSerial := rc.serial.Load()
			if wasSerial {
				if !rc.acquire(ctx) {
					return "", nil, ctx.Err()
				}
				defer rc.release()
			}
			src, items, err := engine.batch(ctx, source, target, segments)
			if err != nil && rc.allowDowngrade && !wasSerial && isRateLimitedError(err) && ctx.Err() == nil {
				rc.serial.Store(true)
				if wErr := waitTranslationRetry(ctx, translationRetryDelay); wErr != nil {
					return "", nil, wErr
				}
				if !rc.acquire(ctx) {
					return "", nil, ctx.Err()
				}
				defer rc.release()
				return engine.batch(ctx, source, target, segments)
			}
			return src, items, err
		},
		single: func(ctx context.Context, source, target, segment string) (string, string, error) {
			wasSerial := rc.serial.Load()
			if wasSerial {
				if !rc.acquire(ctx) {
					return "", "", ctx.Err()
				}
				defer rc.release()
			}
			src, text, err := engine.single(ctx, source, target, segment)
			if err != nil && rc.allowDowngrade && !wasSerial && isRateLimitedError(err) && ctx.Err() == nil {
				rc.serial.Store(true)
				if wErr := waitTranslationRetry(ctx, translationRetryDelay); wErr != nil {
					return "", "", wErr
				}
				if !rc.acquire(ctx) {
					return "", "", ctx.Err()
				}
				defer rc.release()
				return engine.single(ctx, source, target, segment)
			}
			return src, text, err
		},
	}
}

type batchOutcome struct {
	source         string
	translated     map[string]string
	skipped        int
	lastSkipReason string
	fatalErr       error
}

type batchRunHooks struct {
	watchdogTouch func()
	recordSegment func(ok bool, reason string) error
}

func mergeBatchOutcome(dst *batchOutcome, src batchOutcome) {
	if dst.source == "" && translationLanguages[src.source] != "" {
		dst.source = src.source
	}
	maps.Copy(dst.translated, src.translated)
	dst.skipped += src.skipped
	if src.lastSkipReason != "" {
		dst.lastSkipReason = src.lastSkipReason
	}
	if dst.fatalErr == nil && src.fatalErr != nil {
		dst.fatalErr = src.fatalErr
	}
}

// resolveBatchResilient 执行「批量 JSON → 二分拆批 → 单条纯文本降级 → 超长子块切分 → 单条毒丸跳过」容错闭环。
func resolveBatchResilient(
	ctx context.Context,
	engine translationEngine,
	source, target string,
	origBatch, outBatch []string,
	hooks batchRunHooks,
) batchOutcome {
	out := batchOutcome{translated: make(map[string]string, len(origBatch))}
	if ctx.Err() != nil {
		out.fatalErr = ctx.Err()
		return out
	}
	safeMax := safeSegmentRunes(engine.provider)
	if len(origBatch) == 1 && utf8.RuneCountInString(outBatch[0]) > safeMax {
		return resolveLongSegment(ctx, engine, source, target, origBatch[0], outBatch[0], safeMax, hooks)
	}
	src, items, err := engine.batch(ctx, source, target, outBatch)
	if err == nil {
		out.source = src
		for i, orig := range origBatch {
			out.translated[orig] = items[i]
		}
		hooks.watchdogTouch()
		_ = hooks.recordSegment(true, "")
		return out
	}
	if ctx.Err() != nil || (!isSplittableError(err) && isFatalTranslationError(err, ctx)) {
		out.fatalErr = err
		return out
	}
	if len(origBatch) > 1 {
		mid := len(origBatch) / 2
		left := resolveBatchResilient(ctx, engine, source, target, origBatch[:mid], outBatch[:mid], hooks)
		mergeBatchOutcome(&out, left)
		if out.fatalErr != nil {
			return out
		}
		nextSrc := source
		if nextSrc == "auto" && translationLanguages[out.source] != "" {
			nextSrc = out.source
		}
		right := resolveBatchResilient(ctx, engine, nextSrc, target, origBatch[mid:], outBatch[mid:], hooks)
		mergeBatchOutcome(&out, right)
		return out
	}
	return resolveSingleFallback(ctx, engine, source, target, origBatch[0], outBatch[0], hooks)
}

func resolveSingleFallback(ctx context.Context, engine translationEngine, source, target, origSeg, outSeg string, hooks batchRunHooks) batchOutcome {
	src, text, err := engine.single(ctx, source, target, outSeg)
	if err == nil {
		hooks.watchdogTouch()
		_ = hooks.recordSegment(true, "")
		return batchOutcome{source: src, translated: map[string]string{origSeg: text}}
	}
	if ctx.Err() == nil && isTruncatedOrSingleTimeout(err) && utf8.RuneCountInString(outSeg) > minSplitFallbackRunes {
		limit := min(safeSegmentRunes(engine.provider), max(minSplitFallbackRunes, (utf8.RuneCountInString(outSeg)+1)/2))
		return resolveLongSegment(ctx, engine, source, target, origSeg, outSeg, limit, hooks)
	}
	return skipOrAbortSegment(ctx, err, hooks)
}

func resolveLongSegment(ctx context.Context, engine translationEngine, source, target, origSeg, outSeg string, maxRunes int, hooks batchRunHooks) batchOutcome {
	src, text, err := translateSegmentInChunks(ctx, engine, source, target, outSeg, maxRunes, hooks.watchdogTouch)
	if err != nil && ctx.Err() == nil && isTruncatedOrSingleTimeout(err) && maxRunes > minSplitFallbackRunes {
		src, text, err = translateSegmentInChunks(ctx, engine, source, target, outSeg, max(minSplitFallbackRunes, maxRunes/2), hooks.watchdogTouch)
	}
	if err == nil {
		_ = hooks.recordSegment(true, "")
		return batchOutcome{source: src, translated: map[string]string{origSeg: text}}
	}
	return skipOrAbortSegment(ctx, err, hooks)
}

func skipOrAbortSegment(ctx context.Context, err error, hooks batchRunHooks) batchOutcome {
	if isFatalTranslationError(err, ctx) {
		return batchOutcome{translated: map[string]string{}, fatalErr: err}
	}
	reason := extractTranslationFailureMessage(err)
	out := batchOutcome{translated: map[string]string{}, skipped: 1, lastSkipReason: reason}
	if cbErr := hooks.recordSegment(false, reason); cbErr != nil {
		out.fatalErr = cbErr
	}
	return out
}
