package services

import (
	"context"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/omniagent"
)

func (s *AgentService) ProbeEngines(ctx context.Context) ([]agentharness.EngineStatusDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	order := []string{"codex", "codebuddy", "claude", "agy"}
	// 本地引擎超时也要允许查看历史和使用其余引擎。迟到的结果只写入缓冲通道。
	probe, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	type result struct {
		index  int
		status agentharness.EngineStatusDTO
	}
	results := make(chan result, len(order))
	out := make([]agentharness.EngineStatusDTO, len(order)+1)
	for i, id := range order {
		driver := s.drivers[id]
		out[i+1] = agentharness.EngineStatusDTO{ID: id, Name: id, ErrorMessage: "引擎探测超时，请重试", StatusSummary: "引擎探测超时"}
		go func() {
			status, _ := driver.Probe(probe, settings.AgentCredentialMode, sess.ProfileDir)
			results <- result{i + 1, status}
		}()
	}
	out[0] = omniagent.Probe(sess, settings)
	for range order {
		select {
		case r := <-results:
			out[r.index] = r.status
		case <-probe.Done():
			return out, ctx.Err()
		}
	}
	return out, nil
}
