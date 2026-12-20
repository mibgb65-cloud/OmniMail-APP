package automation

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"
	_ "time/tzdata"

	"omnimail/internal/storage"
)

func automationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestNextCalendarTime(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		start, cadence, clock, want string
		weekday                     int
	}{
		{"2026-12-18 09:00", "weekdays", "09:00", "2026-12-21 09:00", 0},
		{"2026-12-18 08:59", "daily", "09:00", "2026-12-18 09:00", 0},
		{"2026-12-18 09:01", "weekly", "09:00", "2026-12-25 09:00", 5},
		{"2026-03-07 18:00", "daily", "02:15", "2026-03-09 02:15", 0},
		{"2026-10-31 18:00", "daily", "01:15", "2026-11-01 01:15", 0},
	} {
		const format = "2006-01-02 15:04"
		now, _ := time.ParseInLocation(format, tt.start, zone)
		task := Task{Cadence: tt.cadence, LocalTime: tt.clock, Weekday: tt.weekday}
		got, err := task.next(now)
		if err != nil || got.Format(format) != tt.want {
			t.Fatalf("%s: %v %v", tt.cadence, got, err)
		}
		again, err := task.next(got)
		if err != nil || again.Day() == got.Day() {
			t.Fatal("重复触发同一天的计划", again, err)
		}
	}
}

func TestScheduleCatchupAndSingleClaim(t *testing.T) {
	db, ctx := automationDB(t), t.Context()
	now := time.Date(2026, 12, 14, 8, 0, 0, 0, time.Local)
	for _, kind := range []string{"daily", "once"} {
		_, err := Save(ctx, db, Task{Name: kind, Prompt: "整理", Cadence: kind, LocalTime: "09:00", LocalDate: "2026-12-14", Enabled: true}, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Schedule(ctx, db, now); err != nil {
		t.Fatal(err)
	}
	if runs, _ := History(ctx, db); len(runs) != 0 {
		t.Fatal("未到执行时间")
	}
	later := now.AddDate(0, 0, 3).Add(2 * time.Hour)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := Schedule(ctx, db, later); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	tasks, err := List(ctx, db)
	if err != nil || len(tasks) != 2 {
		t.Fatal(tasks, err)
	}
	for _, v := range tasks {
		if v.Cadence == "once" && (v.Enabled || v.NextAt != 0) {
			t.Fatal("单次任务未结束")
		}
		if v.Cadence == "daily" && v.NextAt != later.Add(23*time.Hour).UnixMilli() {
			t.Fatal("未合并离线期间错过的执行")
		}
	}
	if runs, err := History(ctx, db); err != nil || len(runs) != 2 {
		t.Fatal(runs, err)
	}
	first, err := Claim(ctx, db, "")
	if err != nil || first == nil || first.TurnID == "" {
		t.Fatal(first, err)
	}
	if second, err := Claim(ctx, db, ""); err != nil || second != nil {
		t.Fatal("已有运行中任务", second, err)
	}
	if err = Recover(ctx, db); err != nil {
		t.Fatal(err)
	}
	second, err := Claim(ctx, db, "")
	if err != nil || second == nil || second.Session.ID == first.Session.ID {
		t.Fatal(second, err)
	}
	if err = Finish(ctx, db, second.ID, "failed", context.DeadlineExceeded); err != nil {
		t.Fatal(err)
	}
	runs, err := History(ctx, db)
	if err != nil || runs[0].Reason != "timeout" || runs[1].Status != "interrupted" {
		t.Fatal(runs, err)
	}
}

func TestSavePauseAndRunNow(t *testing.T) {
	db, ctx := automationDB(t), t.Context()
	now := time.Now()
	base := Task{Name: "执行", Prompt: "指令", Enabled: true, Cadence: "daily", LocalTime: "09:15"}
	for _, bad := range []Task{
		{Cadence: "mail", Sender: "name <name@example.org>"}, {Cadence: "mail", Sender: ""}, {Cadence: "mail", Sender: "xx@example.org", AccountID: "absent"},
		{Cadence: "once", LocalTime: "09:00", LocalDate: "1999-02-01"}, {Cadence: "daily", LocalTime: "25:00"}, {Cadence: "weekly", LocalTime: "03:00", Weekday: 7}, {Cadence: "any", LocalTime: "09:00"},
	} {
		bad.Name, bad.Prompt, bad.Enabled = base.Name, base.Prompt, true
		if _, err := Save(ctx, db, bad, now); err == nil {
			t.Fatal("校验失败", bad.Cadence)
		}
	}
	saved, err := Save(ctx, db, base, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = RunNow(ctx, db, saved.ID, saved.Revision, now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if err = RunNow(ctx, db, saved.ID, saved.Revision, now.UnixMilli()); err == nil {
		t.Fatal("不应重复入队")
	}
	saved.Enabled = false
	paused, err := Save(ctx, db, saved, now)
	if err != nil || paused.NextAt != 0 {
		t.Fatal(err)
	}
	if _, err = Save(ctx, db, saved, now); err == nil {
		t.Fatal("旧版本覆盖了编辑")
	}
	if job, err := Claim(ctx, db, ""); job != nil || err != nil {
		t.Fatal("暂停后沿用旧指令", err)
	}
	if err = Delete(ctx, db, paused.ID, paused.Revision); err != nil {
		t.Fatal(err)
	}
	if runs, err := History(ctx, db); err != nil || len(runs) != 0 {
		t.Fatal(runs, err)
	}
}

func TestRecoverCompletedRun(t *testing.T) {
	db, ctx := automationDB(t), t.Context()
	now := time.Now()
	task, err := Save(ctx, db, Task{Name: "简报", Prompt: "汇总", Cadence: "daily", LocalTime: "09:00"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = RunNow(ctx, db, task.ID, task.Revision, now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	job, err := Claim(ctx, db, "")
	if err != nil || job == nil {
		t.Fatal(job, err)
	}
	if _, err = db.Exec("UPDATE agent_turns SET status='completed' WHERE id=?", job.TurnID); err != nil {
		t.Fatal(err)
	}
	if err = Recover(ctx, db); err != nil {
		t.Fatal(err)
	}
	runs, err := History(ctx, db)
	if err != nil || len(runs) != 1 || runs[0].Status != "completed" {
		t.Fatal(runs, err)
	}
}
