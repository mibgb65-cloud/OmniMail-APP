package omniagent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
)

func proposal(name string, a arguments, src Source) (agentharness.OmniProposal, error) {
	p := agentharness.OmniProposal{Kind: name, Ref: a.Ref, Title: strings.TrimSpace(a.Title), Body: strings.TrimSpace(a.Body), Start: a.Start, End: a.End}
	if p.Title == "" || !config.ValidAiText(p.Title, 100) || strings.ContainsAny(p.Title, "\r\n") {
		return p, ErrScope
	}
	if name == "calendar_preview" {
		if src.Account == "" {
			return p, ErrScope
		}
		start, end, err := a.window()
		if err != nil || end.Sub(start) > 24*time.Hour {
			return p, ErrScope
		}
		input := mailproto.ComposeCalendarInput{Title: p.Title, StartAtMs: start.UnixMilli(), EndAtMs: end.UnixMilli(), Description: p.Body}
		if input.Validate() != nil {
			return p, ErrScope
		}
		return p, nil
	}
	if name != "automation_preview" || p.Body == "" {
		return p, ErrScope
	}
	when, err := time.Parse(time.RFC3339, p.Start)
	if err != nil || !when.After(time.Now()) || when.Year() > 9999 {
		return p, ErrScope
	}
	p.Start = when.Local().Truncate(time.Minute).Format(time.RFC3339)
	return p, nil
}

func oneTimeTask(p agentharness.OmniProposal, start time.Time) automation.Task {
	return automation.Task{Engine: "omni", Name: p.Title, Prompt: p.Body, Cadence: "once", LocalDate: start.Local().Format("2006-01-02"), LocalTime: start.Local().Format("15:04"),
		Workflow: &automation.Workflow{Event: "schedule", Mode: "AND", Actions: []automation.Action{{Type: "agent"}}},
		Options:  &automation.Options{Access: "read"}}
}

// 每次点击只处理一项预览。已确认的项目通过现有业务编号去重。
func (rt Runtime) ApplyProposal(ctx context.Context, turn, ref string) (agentharness.OmniProposal, error) {
	var empty agentharness.OmniProposal
	r, err := Load(rt.Session.DB, turn)
	if err != nil || r.Status != "completed" || r.Background {
		return empty, ErrStale
	}
	if r.Private || r.Progress.Partial {
		r.Scope = r.FingerprintScope
	}
	for _, p := range r.Progress.Proposals {
		if p.ID != ref {
			continue
		}
		saved, err := proposalState(rt.Session.DB, turn, p.ID)
		if err != nil {
			return empty, err
		}
		if saved != "" {
			p.Saved = saved
			return p, nil
		}
		if _, _, err = rt.settings(ctx, r); err != nil {
			return empty, err
		}
		if p.Kind == "configure_automation" {
			return rt.submitAutomation(ctx, r, p)
		}
		start, err := time.Parse(time.RFC3339, p.Start)
		if err != nil {
			return empty, ErrStale
		}
		if p.Kind == "automation_preview" {
			if !start.After(time.Now()) {
				return empty, errors.New("请选择将来的运行时间")
			}
			task := oneTimeTask(p, start)
			task.OriginTurn = turn
			_, err = automation.ProposeChange(ctx, rt.Session.DB, task, time.Now(), ActionID(turn, p.ID), "Omni AI", func(tx *sql.Tx, id string) error {
				p.Saved = id
				_, e := tx.ExecContext(ctx, `INSERT INTO omni_proposals(run_id,ref,result) VALUES(?,?,?)`, turn, p.ID, p.Saved)
				return e
			})
			if err != nil {
				return empty, err
			}
			return p, nil
		}
		if p.Kind != "calendar_preview" {
			return empty, ErrStale
		}
		end, err := time.Parse(time.RFC3339, p.End)
		if err != nil {
			return empty, ErrScope
		}
		for i, source := range r.Sources {
			if r.Progress.Sources[i].Ref != p.Ref || source.Account == "" {
				continue
			}
			return rt.addCalendar(ctx, r.ID, p, source, start, end)
		}
	}
	return empty, ErrScope
}

func proposalState(db *sql.DB, turn, ref string) (string, error) {
	var result string
	err := db.QueryRow(`SELECT result FROM omni_proposals WHERE run_id=? AND ref=?`, turn, ref).Scan(&result)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return result, err
}

func (rt Runtime) addCalendar(ctx context.Context, turn string, p agentharness.OmniProposal, src Source, start, end time.Time) (agentharness.OmniProposal, error) {
	tx, err := rt.Session.DB.BeginTx(ctx, nil)
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	uid := fmt.Sprintf("omni-%s-%s", turn, p.ID)
	_, err = tx.ExecContext(ctx, `INSERT INTO calendar_events(uid,account_id,title,start_at,end_at,timezone,description,rsvp_status,method,source,updated_at)
 VALUES(?,?,?,?,?,?,?,'accepted','PUBLISH','manual',?)`, uid, src.Account, p.Title, start.UnixMilli(), end.UnixMilli(), start.Format("-07:00"), p.Body, time.Now().UnixMilli())
	if err != nil {
		return p, err
	}
	p.Saved = "added"
	_, err = tx.ExecContext(ctx, `INSERT INTO omni_proposals(run_id,ref,result) VALUES(?,?,?)`, turn, p.ID, p.Saved)
	if err != nil {
		return p, err
	}
	return p, tx.Commit()
}

func ProposalStatus(db *sql.DB, turn, ref string) (agentharness.OmniProposal, error) {
	saved, err := proposalState(db, turn, ref)
	return agentharness.OmniProposal{ID: ref, Saved: saved}, err
}
