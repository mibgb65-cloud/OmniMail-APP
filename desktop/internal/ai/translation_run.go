package ai

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func (g *Gateway) translatePending(ctx context.Context, db *sql.DB, k translationCacheKey, in translationInput, req TranslateMailRequest, engine translationBatchFunc) (MailTranslation, error) {
	r := MailTranslation{Source: req.Source, Target: req.Target, Segments: map[string]string{}, TotalSegments: len(in.all)}
	if !req.ForceRefresh {
		cache, err := loadMailTranslationCache(ctx, db, k, in)
		if err != nil {
			return MailTranslation{}, err
		}
		if cache.Found && (req.Source == "auto" || req.Source == cache.Source) {
			r = cache.MailTranslation
		}
	}
	r.ProfileID, r.MailID, r.RequestID = req.ProfileID, req.MailID, req.RequestID
	if r.CompletedSegments == r.TotalSegments {
		return r, nil
	}
	r.Cached = false
	r.FailureMessage = ""
	pending := make([]string, 0, r.TotalSegments-r.CompletedSegments)
	for _, s := range in.all {
		if r.Segments[s] == "" {
			pending = append(pending, s)
		}
	}
	batches, err := batchTranslationSegmentsForProvider(pending, k.provider)
	if err != nil {
		return MailTranslation{}, err
	}
	r.TotalBatches = r.CompletedBatches + len(batches)
	// 强刷先替换旧检查点；零条时退出也不能在重启后冒出旧的完整译文。
	if err := upsertMailTranslationCache(ctx, db, k, in.hash, r); err != nil {
		return MailTranslation{}, err
	}
	g.emitTranslation(r, maps.Clone(r.Segments), r.Subject, true)
	// 验证码标签可能在上一批甚至已缓存段落；必须先按完整上下文脱敏，再挑选待发条目。
	var safe map[string]string
	if in.redact {
		safe = make(map[string]string, len(in.all))
		for i, s := range redactOTPInSegments(in.all) {
			safe[in.all[i]] = RedactOutgoingPrompt(s)
		}
	}
	for _, batch := range batches {
		outbound := batch
		if safe != nil {
			outbound = make([]string, len(batch))
			for i, s := range batch {
				outbound[i] = safe[s]
			}
		}
		var source string
		var translated []string
		err := ctx.Err()
		if err == nil {
			source, translated, err = engine(ctx, req.Source, req.Target, outbound)
		}
		// 停止 IPC/引擎不应取消已经校验成功的批次写盘；数据库操作仍有明确时限。
		save := func() error {
			saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			return upsertMailTranslationCache(saveCtx, db, k, in.hash, r)
		}
		if err != nil {
			if !errors.Is(ctx.Err(), context.Canceled) {
				r.FailureMessage = "翻译服务未能完成此批请求"
				var appErr *apperr.AppError
				if errors.As(err, &appErr) && appErr.Code == apperr.CodeTranslationFailed {
					r.FailureMessage = appErr.Message
				}
			}
			if saveErr := save(); saveErr != nil {
				return MailTranslation{}, saveErr
			}
			if r.CompletedSegments == 0 {
				return MailTranslation{}, err
			}
			return r, nil
		}
		if r.Source == "auto" && translationLanguages[source] != "" {
			r.Source = source
		}
		delta := make(map[string]string, len(batch))
		for i, s := range batch {
			delta[s] = translated[i]
		}
		maps.Copy(r.Segments, delta)
		r.Subject = r.Segments[in.subject]
		r.CompletedSegments = len(r.Segments)
		r.CompletedBatches++
		if err := save(); err != nil {
			return MailTranslation{}, err
		}
		g.emitTranslation(r, delta, delta[in.subject], false)
	}
	return r, nil
}

func (g *Gateway) emitTranslation(r MailTranslation, delta map[string]string, subject string, initial bool) {
	if g.bus == nil {
		return
	}
	g.bus.Emit(events.MailTranslationBatch, events.MailTranslationBatchPayload{
		MailTranslationRequestKey: events.MailTranslationRequestKey{ProfileID: r.ProfileID, MailID: r.MailID, RequestID: r.RequestID},
		Source:                    r.Source, Subject: subject, Segments: delta, Initial: initial, Cached: initial && len(delta) > 0,
		CompletedSegments: r.CompletedSegments, TotalSegments: r.TotalSegments,
		CompletedBatches: r.CompletedBatches, TotalBatches: r.TotalBatches,
	})
}
