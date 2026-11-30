package ai

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"sync"
	"sync/atomic"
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
	outbound := buildOutboundBatches(in, batches)

	workers := resolveWorkerCount(g.translationWorkers, k.provider, len(batches))
	wd := newTranslationWatchdog(ctx, engine.singleTimeout, len(batches), g.translationWatchdog, g.translationMaxCap)
	defer wd.Stop()
	poolCtx, stopPool := context.WithCancel(wd.Context())
	defer stopPool()

	rateCtrl := newRateControl(workers > 1)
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
				stopPool()
				return markFatalEngine(translationServiceFailure("连续多条片段翻译失败，已触发熔断停止并保存当前进度"))
			}
			return nil
		},
	}

	save := func() error {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return upsertMailTranslationCache(saveCtx, db, k, in.hash, r)
	}

	var commitMu sync.Mutex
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

	first := resolveBatchResilient(poolCtx, wrappedEngine, r.Source, req.Target, batches[0], outbound[0], hooks)
	applyCommit(batches[0], first)

	if fatalErr == nil && saveErr == nil && len(batches) > 1 && poolCtx.Err() == nil {
		sourceHint := r.Source
		ready := make(map[int]batchOutcome, len(batches)-1)
		nextCommit := 1
		var nextJob atomic.Int32
		var wg sync.WaitGroup
		poolSize := min(workers, len(batches)-1)
		for wID := range poolSize {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for {
					if workerID > 0 && rateCtrl.serial.Load() {
						return
					}
					idx := int(nextJob.Add(1))
					if idx >= len(batches) || poolCtx.Err() != nil {
						return
					}
					out := resolveBatchResilient(poolCtx, wrappedEngine, sourceHint, req.Target, batches[idx], outbound[idx], hooks)
					commitMu.Lock()
					ready[idx] = out
					for nextCommit < len(batches) && fatalErr == nil && saveErr == nil {
						cur, ok := ready[nextCommit]
						if !ok {
							break
						}
						delete(ready, nextCommit)
						applyCommit(batches[nextCommit], cur)
						nextCommit++
					}
					commitMu.Unlock()
				}
			}(wID)
		}
		wg.Wait()
	}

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
		if lastSkipReason == "" {
			lastSkipReason = "翻译服务未能完成此批请求"
		}
		r.FailureMessage = lastSkipReason
		if err := save(); err != nil {
			return MailTranslation{}, err
		}
		return MailTranslation{}, translationServiceFailure(lastSkipReason)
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
