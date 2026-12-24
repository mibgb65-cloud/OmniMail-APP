package ai

import (
	"context"
	"sync"
)

// 首批与后续批次同时发出，只有调度方按原文顺序提交结果。
// 限制预取窗口，避免首批受阻时把整封邮件都发给服务。
func orderedTranslations[T any](ctx context.Context, workers, count int, run func(context.Context, int) T, commit func(int, T) bool) {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()
	type result struct {
		index int
		value T
	}
	workers = max(1, min(workers, count))
	results := make(chan result, workers)
	ready := make(map[int]T, workers)
	next, submitted, active := 0, 0, 0
	for next < count && ctx.Err() == nil {
		for active < workers && submitted < count && submitted-next < 2*workers {
			i := submitted
			submitted++
			active++
			wg.Go(func() {
				results <- result{i, run(ctx, i)}
			})
		}
		select {
		case <-ctx.Done():
			return
		case item := <-results:
			active--
			ready[item.index] = item.value
		}
		for ctx.Err() == nil {
			value, ok := ready[next]
			if !ok {
				break
			}
			if !commit(next, value) {
				return
			}
			delete(ready, next)
			next++
		}
	}
}
