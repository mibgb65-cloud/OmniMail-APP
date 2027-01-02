package mailimport

func (d *dedupIndex) threadLookup() map[string]string {
	if d == nil || !d.enabled {
		return nil
	}
	return d.threads
}

// 只有写协程读写会话映射；并发收信新增的记录由 refresh 补入。
func (d *dedupIndex) rememberThread(rfcID, threadID string) {
	if d == nil || !d.enabled || threadID == "" {
		return
	}
	if key := normalizeRFCKey(rfcID); key != "" {
		if _, ok := d.threads[key]; !ok {
			d.threads[key] = threadID
		}
	}
}
