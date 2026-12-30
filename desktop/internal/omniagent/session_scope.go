package omniagent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

// 会话记忆随模型、共享设置、知识目录、资料库文件版本和记忆开关隔离，不随选中的邮件或确认模式变化。
func memoryScope(s config.AppSettings, cfg ai.ProviderConfig, knowledge []string) string {
	slices.Sort(knowledge)
	return digest([]any{"memory-v1", target(cfg), ai.AgentSharing(s), s.OmniRevision, s.OmniMemory, s.AgentKnowledgeDir, knowledge})
}

// 本轮未选资料库文件时沿用会话最近绑定的文件并复核当前版本，避免续接时丢失记忆或复用旧内容。
func (rt Runtime) sessionKnowledge(ctx context.Context, s config.AppSettings, session string, selected []Source) ([]string, error) {
	var knowledge []string
	for _, src := range selected {
		if src.Kind == "knowledge" {
			knowledge = append(knowledge, src.ID+"\x00"+src.Version)
		}
	}
	if len(knowledge) > 0 || session == "" {
		return knowledge, nil
	}
	var raw string
	err := rt.Session.DB.QueryRowContext(ctx, `SELECT checkpoint FROM omni_runs
 WHERE session_id=? AND scope NOT LIKE 'cleared-%' AND coalesce(json_extract(checkpoint,'$.Background'),0)=0
 AND EXISTS (SELECT 1 FROM json_each(coalesce(json_extract(checkpoint,'$.Sources'),'[]'))
  WHERE json_extract(value,'$.Kind')='knowledge')
 ORDER BY rowid DESC LIMIT 1`, session).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state State
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return nil, err
	}
	for _, src := range state.Sources {
		if src.Kind != "knowledge" {
			continue
		}
		version, err := knowledgeVersion(ctx, s.AgentKnowledgeDir, src.ID)
		if err != nil {
			version = "unavailable"
		}
		knowledge = append(knowledge, src.ID+"\x00"+version)
	}
	return knowledge, nil
}

func (r *Run) memoryKey() string {
	if r.MemoryScope != "" {
		return r.MemoryScope
	}
	return r.Scope
}
