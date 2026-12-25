package syncer

func (w *SyncWorker) runTriggeredSyncCycle() error {
	slot := w.waitTriggeredSlot()
	if slot == nil {
		return w.ctx.Err()
	}
	defer func() { <-slot }()
	if err := w.ctx.Err(); err != nil {
		return err
	}
	if slot == w.inboxSem {
		source, pending := w.state.consumeInboxTrigger()
		if pending {
			w.signalWake()
		}
		return w.runSyncCycle(w.ctx, triggerModeInboxOnly, source)
	}
	mode, source := w.state.consumeTrigger()
	if mode == triggerModeNone {
		return nil
	}
	return w.runSyncCycle(w.ctx, mode, source)
}

// 常规同步饱和时为已初始化的收件箱保留一个槽位。等待期间到来的 IDLE 信号也能使用它。
func (w *SyncWorker) waitTriggeredSlot() chan struct{} {
	for w.ctx.Err() == nil {
		select {
		case w.sem <- struct{}{}:
			return w.sem
		default:
		}
		var inbox chan struct{}
		if w.inboxSem != nil && w.state.hasInboxTrigger() && w.hasSeededInbox() {
			inbox = w.inboxSem
		}
		select {
		case w.sem <- struct{}{}:
			return w.sem
		case inbox <- struct{}{}:
			return inbox
		case <-w.wakeCh:
		case <-w.ctx.Done():
			return nil
		}
	}
	return nil
}
