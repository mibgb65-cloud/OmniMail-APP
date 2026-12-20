package agentharness

import "context"

type QuotaWindow struct {
	UsedPercent        int   `json:"usedPercent"`
	WindowDurationMins int   `json:"windowDurationMins"`
	ResetsAt           int64 `json:"resetsAt"`
}

func (d *CodexDriver) Quota(ctx context.Context, mode, profileDir string) ([]QuotaWindow, error) {
	var windows []QuotaWindow
	err := d.withWorkspace(ctx, mode, profileDir, "", func(rpc *stdioRPC, _ string) error {
		var err error
		windows, err = readCodexQuota(rpc)
		return err
	})
	return windows, err
}

func readCodexQuota(rpc *stdioRPC) ([]QuotaWindow, error) {
	type limits struct{ Primary, Secondary *QuotaWindow }
	var data struct {
		RateLimits          limits
		RateLimitsByLimitId map[string]limits
	}
	if err := rpc.call("account/rateLimits/read", map[string]any{}, false, &data, nil); err != nil {
		return nil, err
	}
	snapshot, ok := data.RateLimitsByLimitId["codex"]
	if !ok {
		snapshot = data.RateLimits
	}
	windows := []QuotaWindow{}
	for _, w := range []*QuotaWindow{snapshot.Primary, snapshot.Secondary} {
		if w != nil && w.UsedPercent >= 0 && w.UsedPercent <= 100 && w.WindowDurationMins >= 0 {
			windows = append(windows, *w)
		}
	}
	return windows, nil
}
