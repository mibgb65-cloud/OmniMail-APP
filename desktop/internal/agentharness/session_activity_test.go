package agentharness

import (
	"omnimail/internal/storage"
	"testing"
)

func TestActivityAndArchiveSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	thread, err := CreateSession(db, "codex", "合成会话", "")
	if err != nil {
		t.Fatal(err)
	}
	_, turn, err := BeginTurn(db, thread.ID, "", "任务")
	if err != nil {
		t.Fatal(err)
	}
	if err = UpdateTurnOutcome(db, turn.ID, "已完成", "", nil, "completed"); err != nil {
		t.Fatal(err)
	}
	if err = SaveProgress(db, turn.ID, CodexProgress{CanSteer: true, RequestID: "expired", Usage: &TokenUsage{Total: 12}, Plan: []PlanStep{{Step: "核对", Status: "completed"}}}); err != nil {
		t.Fatal(err)
	}
	child, err := ForkSession(db, thread, "branch", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = SetSessionArchived(db, thread.ID, true); err != nil {
		t.Fatal(err)
	}
	if err = storage.CheckpointAndClose(db); err != nil {
		t.Fatal(err)
	}
	db, err = storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	saved, err := GetSession(db, thread.ID)
	if err != nil || !saved.Archived {
		t.Fatal("归档丢失", err)
	}
	for _, id := range []string{thread.ID, child.ID} {
		turns, err := GetSessionTurns(db, id)
		if err != nil || len(turns) != 2 {
			t.Fatal("历史数量错误", err)
		}
		p := turns[1].Progress
		if p == nil || p.Usage.Total != 12 || len(p.Plan) != 1 || p.CanSteer || p.RequestID != "" {
			t.Fatal("归档进度不完整或保留了过期操作")
		}
	}
	if err = SetSessionArchived(db, thread.ID, false); err != nil {
		t.Fatal(err)
	}
	items, err := ListSessions(db, "codex")
	if err != nil || len(items) != 2 || items[0].Archived || items[1].Archived {
		t.Fatal("恢复失败", err)
	}
}
