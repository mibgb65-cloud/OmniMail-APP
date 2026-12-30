package services

import (
	"context"
	"sync"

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
	out := make([]agentharness.EngineStatusDTO, len(order))
	var wg sync.WaitGroup
	for idx, id := range order {
		drv := s.drivers[id]
		wg.Add(1)
		go func(i int, d agentharness.Driver) {
			defer wg.Done()
			st, _ := d.Probe(ctx, settings.AgentCredentialMode, sess.ProfileDir)
			out[i] = st
		}(idx, drv)
	}
	wg.Wait()
	return append([]agentharness.EngineStatusDTO{omniagent.Probe(sess, settings)}, out...), nil
}
