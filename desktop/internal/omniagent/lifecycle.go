package omniagent

import (
	"context"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/config"
)

func (rt Runtime) Interrupt(r *Run) error {
	r.resolved = resolution{}
	r.Progress.Waiting = nil
	return rt.save(r, "interrupted", "执行中断，请检查后继续。")
}

// 配置改变时只取消已失效的任务，保留普通显示偏好变更期间的对话。
func (rt Runtime) Revoked(ctx context.Context) ([]string, error) {
	rows, err := rt.Session.DB.QueryContext(ctx, `SELECT id FROM omni_runs WHERE status IN ('running','waiting_permission','waiting_input','interrupted')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	s := config.LoadProfileSettings(rt.Session.ProfileDir)
	cfg, err := ai.AgentProvider(rt.Session, s)
	var invalid []string
	for _, id := range ids {
		r, e := Load(rt.Session.DB, id)
		if e == nil && (err != nil || scope(s, cfg, r) != r.Scope) {
			invalid = append(invalid, id)
		}
	}
	return invalid, nil
}

// 不依赖窗口打开。超时后释放会话，停止后续模型调用和排队任务。
func (rt Runtime) Expire(ctx context.Context) {
	db := rt.Session.DB
	for ctx.Err() == nil {
		var id string
		err := db.QueryRowContext(ctx, `SELECT id FROM omni_runs WHERE status IN ('waiting_permission','waiting_input') AND json_extract(checkpoint,'$.Progress.waiting.expiresAt')<=? LIMIT 1`, time.Now().UnixMilli()).Scan(&id)
		if err != nil {
			return
		}
		r, err := Load(db, id)
		if err != nil {
			return
		}
		w := r.Progress.Waiting
		if w == nil || w.ExpiresAt > time.Now().UnixMilli() {
			continue
		}
		r.record("decision", w.Kind, "expired")
		r.Progress.Waiting = nil
		if rt.save(r, "cancelled", r.withReceipts("确认已过期，请重新提交任务。")) != nil {
			return
		}
	}
}
