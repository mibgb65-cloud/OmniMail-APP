package ai

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"sync"
	"time"

	"omnimail/internal/events"
)

func (g *Gateway) translatePending(ctx context.Context, db *sql.DB, k translationCacheKey, in translationInput, req TranslateMailRequest, engine translationEngine) (MailTranslation, error) {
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
	r.Cached, r.FailureMessage, r.FailedSegments = false, "", 0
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
	if err := upsertMailTranslationCache(ctx, db, k, in.hash, r); err != nil {
		return MailTranslation{}, err
	}
	g.emitTranslation(r, maps.Clone(r.Segments), r.Subject, true)
	outbound := buildOutboundBatches(in, batches, engine)

	limit := translationWorkerLimit(g.translationWorkers, k.provider)
	workers := min(limit, len(batches))
	wd := newTranslationWatchdog(ctx, engine.singleTimeout, len(batches), g.translationWatchdog, g.translationMaxCap)
	defer wd.Stop()
	poolCtx, stopPool := context.WithCancel(wd.Context())
	defer stopPool()

	// 对话收件箱可能同时翻译多封邮件，同一渠道共用并发额度。
	slots, _ := g.translationSlots.LoadOrStore(k.provider, make(chan struct{}, limit))
	rateCtrl := newRateControl(workers > 1, slots.(chan struct{}))
	if len(batches) == 1 {
		engine.chunkWorkers = limit
	}
	wrappedEngine := rateCtrl.wrapEngine(engine)

	var cbMu sync.Mutex
	consecutiveFails := 0
	hooks := batchRunHooks{
		watchdogTouch: wd.Touch,
		recordSegment: func(ok bool, _ string) error {
			cbMu.Lock()
			defer cbMu.Unlock()
			if ok {
				consecutiveFails = 0
				return nil
			}
			consecutiveFails++
			if consecutiveFails >= 3 {
				return markFatalEngine(translationServiceFailure("连续多条片段翻译失败，已停止翻译并保存当前进度"))
			}
			return nil
		},
	}

	save := func() error {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return upsertMailTranslationCache(saveCtx, db, k, in.hash, r)
	}

	var fatalErr, saveErr error
	var lastSkipReason string
	applyCommit := func(origBatch []string, out batchOutcome) {
		if r.Source == "auto" && translationLanguages[out.source] != "" {
			r.Source = out.source
		}
		if len(out.translated) > 0 {
			maps.Copy(r.Segments, out.translated)
			r.Subject = r.Segments[in.subject]
			r.CompletedSegments = len(r.Segments)
		}
		r.FailedSegments += out.skipped
		if out.lastSkipReason != "" {
			lastSkipReason = out.lastSkipReason
			r.FailureMessage = out.lastSkipReason
		}
		if len(out.translated) == len(origBatch) && out.skipped == 0 && out.fatalErr == nil {
			r.CompletedBatches++
		}
		if len(out.translated) > 0 || out.skipped > 0 {
			if err := save(); err != nil {
				saveErr = err
				stopPool()
				return
			}
			g.emitTranslation(r, out.translated, out.translated[in.subject], false)
		}
		if out.fatalErr != nil {
			fatalErr = out.fatalErr
			stopPool()
		}
	}

	source := r.Source
	orderedTranslations(poolCtx, workers, len(batches), func(ctx context.Context, i int) batchOutcome {
		return resolveBatchResilient(ctx, wrappedEngine, source, req.Target, batches[i], outbound[i], hooks)
	}, func(i int, out batchOutcome) bool {
		applyCommit(batches[i], out)
		return fatalErr == nil && saveErr == nil
	})

	if saveErr != nil {
		return MailTranslation{}, saveErr
	}
	if wdErr := wd.TimeoutError(); wdErr != nil {
		fatalErr = wdErr
	} else if fatalErr == nil && ctx.Err() != nil {
		fatalErr = ctx.Err()
	}
	if fatalErr != nil {
		if !errors.Is(ctx.Err(), context.Canceled) {
			r.FailureMessage = extractTranslationFailureMessage(fatalErr)
		}
		if err := save(); err != nil {
			return MailTranslation{}, err
		}
		if r.CompletedSegments == 0 {
			return MailTranslation{}, fatalErr
		}
		return r, nil
	}
	if r.FailedSegments > 0 && r.CompletedSegments == 0 {
		failure := ensureTranslationServiceFailure(lastSkipReason)
		r.FailureMessage = extractTranslationFailureMessage(failure)
		if err := save(); err != nil {
			return MailTranslation{}, err
		}
		return MailTranslation{}, failure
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
		CompletedSegments: r.CompletedSegments, TotalSegments: r.TotalSegments, FailedSegments: r.FailedSegments,
		CompletedBatches: r.CompletedBatches, TotalBatches: r.TotalBatches,
	})
}
