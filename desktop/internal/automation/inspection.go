package automation

import (
	"context"
	"database/sql"
	"encoding/json"
	"omnimail/internal/profilemgr"
	"time"
)

type Catalog func(context.Context, *profilemgr.Session, string) (any, error)

func (q Inquiry) Inspect(ctx context.Context, s *profilemgr.Session, catalog Catalog) (string, error) {
	if err := q.Validate(); err != nil {
		return "", err
	}
	if (q.Section == "capabilities" || q.Section == "models") && catalog != nil {
		data, err := catalog(ctx, s, q.Query)
		if err != nil {
			return "", err
		}
		return q.page(data)
	}
	return q.Read(ctx, s.DB)
}

func (q Inquiry) page(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return pageText(string(data), q.Offset)
}

func (q Inquiry) inspect(ctx context.Context, db *sql.DB, t Task) (string, error) {
	if q.Section == "preview" {
		w := editableTask(t).Workflow
		if !w.messageEvent() {
			return q.page(map[string]any{"event": w.Event, "actions": w.Actions, "nextAt": t.NextAt})
		}
		preview, err := Preview(ctx, db, *w, time.Now())
		if err != nil {
			return "", err
		}
		return q.page(map[string]any{"hitCount": preview.HitCount, "event": w.Event, "actions": w.Actions, "runtimeSemantic": w.Semantic != ""})
	}
	runs, err := HistoryPage(ctx, db, t.ID, 0)
	if err != nil {
		return "", err
	}
	for i := range runs {
		runs[i].Subject = ""
	}
	return q.page(runs)
}
