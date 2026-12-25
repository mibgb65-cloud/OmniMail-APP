package services

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/automation"
	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
)

func TestOmniKnowledgeVersionAndProjection(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "report.txt")
	if err := os.WriteFile(file, []byte("sample-file-text user@example.test"), 0600); err != nil {
		t.Fatal(err)
	}
	f := newOmniFixture(t, false, func(n int, in string) string {
		if strings.Contains(in, "report.txt") || strings.Contains(in, "user@example.test") {
			t.Error("file metadata leaked")
		}
		if n == 1 || n == 3 {
			return toolReply(toolRequest{"read_selected_mail", `{"ref":"M1","offset":0}`})
		}
		if !strings.Contains(in, "sample-file-text") {
			t.Error("no text from file")
		}
		return textReply("依据 [M1]")
	})
	if _, err := f.svc.mgr.UpdateAppSettings(config.AppSettingsPatch{AgentKnowledgeDir: &root}); err != nil {
		t.Fatal(err)
	}
	req := f.request()
	req.WorkspaceContext.Screen = "knowledge"
	req.WorkspaceContext.References = []mcpserver.WorkspaceReference{{Kind: "knowledge", ID: "report.txt"}}
	out := f.send(req)
	turn := f.wait(out, "waiting_permission")
	f.decide(turn, "allow", "")
	if final := f.wait(out, "completed"); final.Progress.Omni.Partial || !final.Progress.Omni.Sources[0].Read {
		t.Fatalf("unverified file %+v", final)
	}
	out = f.send(req)
	turn = f.wait(out, "waiting_permission")
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, []byte("edited-file-text user@example.test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Chtimes(file, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err = f.svc.ResolveRunDecision(context.Background(), turn.ID, turn.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("file replaced during permission wait")
	}
	f.wait(out, "cancelled")
	if f.calls.Load() != 3 {
		t.Fatal("outbound request after source replacement")
	}
}

func TestOmniThreadAndFalseClaim(t *testing.T) {
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(toolRequest{"get_thread", `{"ref":"M1"}`})
		}
		if !strings.Contains(in, "改到北京时间") || strings.Contains(in, "HiddenName") || strings.Contains(in, "HiddenSubject") {
			t.Error("invalid projection")
		}
		return textReply("[S1] 已经帮你发送了回复。")
	})
	out := f.send(f.request("one"))
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	turn := f.wait(out, "completed")
	p := turn.Progress.Omni
	if !p.Partial || len(p.Sources) != 2 || p.Sources[1].Ref != "S1" || p.Sources[1].ID != "two" || strings.Contains(turn.Content, "已经帮你") || f.count("outbox_jobs") != 0 {
		t.Fatal(turn)
	}
}

func TestOmniCalendarAndTaskConfirmations(t *testing.T) {
	when := time.Now().Add(72 * time.Hour).UTC().Format(time.RFC3339)
	f := newOmniFixture(t, false, func(n int, in string) string {
		if n == 1 {
			return toolReply(readFirst, toolRequest{"calendar_preview", `{"ref":"M1","title":"讨论","start":"2027-01-12T16:30:00+08:00","end":"2027-01-12T17:00:00+08:00","body":"备注"}`}, toolRequest{"automation_preview", `{"start":"` + when + `","title":"提醒","body":"检查时间"}`})
		}
		return textReply("请确认预览。")
	})
	turn := f.wait(f.send(f.request("one")), "completed")
	if len(turn.Progress.Omni.Proposals) != 2 || f.count("calendar_events") != 2 || f.count("agent_automations") != 0 {
		t.Fatal(turn)
	}
	for _, ref := range []string{"P1", "P2", "P1", "P2"} {
		p, err := f.svc.OmniProposalAction(t.Context(), f.sess.Meta.ID, turn.ID, ref, true)
		if err != nil || p.Saved == "" {
			t.Fatal(ref, p, err)
		}
	}
	tasks, err := automation.List(t.Context(), f.sess.DB)
	if err != nil || len(tasks) != 1 || tasks[0].Enabled || tasks[0].Engine != "omni" || f.count("calendar_events") != 3 {
		t.Fatal(tasks, err)
	}
}

func TestOmniRejectsInventedEvidenceAndChangedCalendar(t *testing.T) {
	f := newOmniFixture(t, true, func(n int, _ string) string {
		if n == 1 {
			return toolReply(readFirst, freeTime)
		}
		return textReply("不应发送")
	})
	out := f.send(f.request("one"))
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	f.decide(f.wait(out, "waiting_permission"), "allow", "")
	pending := f.wait(out, "waiting_permission")
	if _, err := f.sess.DB.Exec(`DELETE FROM calendar_events WHERE uid='event1'`); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ResolveRunDecision(t.Context(), pending.ID, pending.Progress.Omni.Seq, "allow", ""); err == nil {
		t.Fatal("old results still accepted")
	}
	f.wait(out, "cancelled")
	if f.calls.Load() != 1 {
		t.Fatal(f.calls.Load())
	}
}
