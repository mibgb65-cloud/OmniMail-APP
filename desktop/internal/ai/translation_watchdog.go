package ai

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultTranslationWatchdog = 90 * time.Second
	minTranslationTotalCap     = 5 * time.Minute
	maxTranslationTotalCap     = 15 * time.Minute
	perBatchCapBudget          = 25 * time.Second
)

type translationWatchdog struct {
	parent              context.Context
	capCtx              context.Context
	capCancel           context.CancelFunc
	runCtx              context.Context
	runCancel           context.CancelFunc
	inactivity          time.Duration
	mu                  sync.Mutex
	timer               *time.Timer
	stopped             bool
	inactivityTriggered atomic.Bool
}

func clampTranslationDuration(d, minDur, maxDur time.Duration) time.Duration {
	if d < minDur {
		return minDur
	}
	if d > maxDur {
		return maxDur
	}
	return d
}

func newTranslationWatchdog(
	parent context.Context,
	singleTimeout time.Duration,
	pendingBatches int,
	overrideInactivity time.Duration,
	overrideMaxCap time.Duration,
) *translationWatchdog {
	inactivity := max(defaultTranslationWatchdog, 3*singleTimeout)
	if overrideInactivity > 0 {
		inactivity = overrideInactivity
	}
	maxCap := clampTranslationDuration(
		time.Duration(max(1, pendingBatches))*perBatchCapBudget,
		minTranslationTotalCap,
		maxTranslationTotalCap,
	)
	if overrideMaxCap > 0 {
		maxCap = overrideMaxCap
	}

	capCtx, capCancel := context.WithTimeout(parent, maxCap)
	runCtx, runCancel := context.WithCancel(capCtx)
	wd := &translationWatchdog{
		parent:     parent,
		capCtx:     capCtx,
		capCancel:  capCancel,
		runCtx:     runCtx,
		runCancel:  runCancel,
		inactivity: inactivity,
	}
	wd.timer = time.AfterFunc(inactivity, func() {
		wd.inactivityTriggered.Store(true)
		runCancel()
	})
	return wd
}

func (w *translationWatchdog) Context() context.Context {
	return w.runCtx
}

// Touch 在任意批次、单条或长段子块完成时重置活跃看门狗计时器。
func (w *translationWatchdog) Touch() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.stopped && w.timer != nil {
		w.timer.Reset(w.inactivity)
	}
}

func (w *translationWatchdog) Stop() {
	w.mu.Lock()
	if !w.stopped {
		w.stopped = true
		if w.timer != nil {
			w.timer.Stop()
		}
	}
	w.mu.Unlock()
	w.runCancel()
	w.capCancel()
}

func (w *translationWatchdog) TimeoutError() error {
	if w.inactivityTriggered.Load() {
		return markFatalEngine(translationServiceFailure("长时间无进展，已保存当前进度"))
	}
	if w.parent.Err() == nil && errors.Is(w.capCtx.Err(), context.DeadlineExceeded) {
		return markFatalEngine(translationServiceFailure("超过单封邮件最大安全等待时长，已保存当前进度"))
	}
	return nil
}
