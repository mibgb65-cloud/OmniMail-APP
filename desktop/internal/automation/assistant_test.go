package automation

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"
)

const linkedChange = `{"name":"处理询价","workflow":{"event":"rule_hit","target":"r","accounts":["a"],"mode":"AND","conditions":[{"mode":"OR","children":[{"field":"subject","operator":"contains","value":"询价"},{"field":"has_attachment","operator":"equals","value":"true"}]}],"exclude":[{"field":"automated","value":"true"}],"actions":[{"type":"star"},{"type":"todo","target":"核对报价","days":1}]}}`

func (f flowTest) suggest(c Change) Task {
	f.Helper()
	prepared, err := PrepareChange(f.Context(), f.db, c, "codex", f.now)
	if err != nil {
		f.Fatal(err)
	}
	task, err := ProposeChange(f.Context(), f.db, prepared, f.now, "turn", "Codex", nil)
	if err != nil {
		f.Fatal(err)
	}
	return task
}

func TestAssistantCreateEditAndPreserveIdentity(t *testing.T) {
	f := flows(t)
	f.exec(`INSERT INTO inbox_rules(id,name,conditions_json,actions_json,account_scope,updated_at) VALUES ('r','询价','[]','[]','a',1)`)
	ctx := t.Context()
	draft := f.suggest(Change{Changes: linkedChange})
	if draft.Enabled || draft.ProposedBy != "Codex" || draft.NextAt != 0 || draft.Workflow.Event != "rule_hit" {
		t.Fatal(draft)
	}
	if retry := f.suggest(Change{Changes: linkedChange}); retry.ID != "" {
		t.Fatal("重复提案")
	}
	draft.Enabled = true
	original, err := Save(ctx, f.db, draft, f.now)
	if err != nil {
		t.Fatal(err)
	}
	f.exec(`INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at,status) VALUES (?,'initial',1,'completed')`, original.ID)
	patch := Change{TaskID: original.ID, Revision: original.Revision, Changes: `{"name":"重要询价","workflow":{"delay":20,"actions":[{"type":"notify"}]}}`}
	proposal := f.suggest(patch)
	tasks, err := List(ctx, f.db)
	if err != nil || len(tasks) != 2 || tasks[0].Edit == nil || tasks[0].Edit.ID != original.ID || !tasks[0].Edit.Enabled || tasks[1].Name != original.Name {
		t.Fatal(tasks, err)
	}
	if proposal.Workflow.Delay != 20 || len(proposal.Workflow.Conditions[0].Children) != 2 || len(proposal.Workflow.Exclude) != 1 || len(proposal.Workflow.Actions) != 1 || proposal.Workflow.Target != "r" || proposal.Workflow.Accounts[0] != "a" {
		t.Fatal(proposal.Workflow)
	}
	if _, err = Save(ctx, f.db, proposal, f.now); err == nil {
		t.Fatal("允许提案顺带暂停原任务")
	}
	proposal.Enabled = true
	proposal.Edit = &EditTarget{ID: "another", Revision: 88}
	proposal.Name = "人工复核"
	result, err := Save(ctx, f.db, proposal, f.now)
	if err != nil || result.ID != original.ID || result.Revision != original.Revision+1 || result.ProposedBy != "" || !result.Enabled || result.Name != "人工复核" {
		t.Fatal(result, err)
	}
	f.count("SELECT count(*) FROM automation_edits", 0)
	f.count("SELECT count(*) FROM agent_automations", 1)
	f.count("SELECT count(*) FROM agent_automation_runs WHERE status='completed'", 1)
	if _, err = Save(ctx, f.db, proposal, f.now); err == nil {
		t.Fatal("重复应用")
	}
	if _, err = PrepareChange(ctx, f.db, patch, "codex", f.now); err == nil {
		t.Fatal("允许沿用旧版本")
	}
}

func TestAssistantEditConflictsAndDiscard(t *testing.T) {
	f := flows(t)
	ctx := t.Context()
	original, err := Save(ctx, f.db, Task{Name: "旧任务", Cadence: "mail", AccountID: "a", Sender: "peer@vendor.test", Subject: "报价", Prompt: "汇总", Engine: "codex"}, f.now)
	if err != nil {
		t.Fatal(err)
	}
	change := Change{TaskID: original.ID, Revision: 1, Changes: `{"prompt":"翻译"}`}
	proposal := f.suggest(change)
	if proposal.Workflow.Event != "received" || proposal.Workflow.Accounts[0] != "a" || len(proposal.Workflow.Conditions) != 2 || proposal.Workflow.Conditions[0].Value != original.Sender || proposal.Edit.Enabled {
		t.Fatal(proposal)
	}
	if err = Delete(ctx, f.db, proposal.ID, 1); err != nil {
		t.Fatal(err)
	}
	f.count("SELECT count(*) FROM agent_automations WHERE enabled=0 AND proposed_by=''", 1)
	suggestion := f.suggest(change)
	applied, err := Save(ctx, f.db, suggestion, f.now)
	if err != nil || applied.Enabled || applied.ID != original.ID || applied.Prompt != "翻译" {
		t.Fatal(applied, err)
	}
	change.Revision, change.Changes = applied.Revision, `{"name":"改名"}`
	stale := f.suggest(change)
	applied.Name = "人工改名"
	applied, err = Save(ctx, f.db, applied, f.now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Save(ctx, f.db, stale, f.now); err == nil {
		t.Fatal("覆盖了人工修改")
	}
	f.count("SELECT count(*) FROM automation_edits", 1)
	if err = Delete(ctx, f.db, applied.ID, applied.Revision); err != nil {
		t.Fatal(err)
	}
	f.count("SELECT count(*) FROM agent_automations", 0)
}

func TestAssistantInputAndTransaction(t *testing.T) {
	f := flows(t)
	for _, raw := range []string{linkedChange, `{"workflow":null}`, `{"name":"a","enabled":true,"workflow":{"event":"received"}}`, `{"workflow":{"event":"received","extra":1}}`, `{"name":"x","workflow":{"event":"received","actions":[{"type":"star","id":"x"}]}}`, `{"name":"a","name":"b","workflow":{}}`, `{"workflow":{"event":"received","actions":[]},"id":"x"}`, `{"name":"任务","workflow":{"event":"received","accounts":["no"],"actions":[{"type":"notify"}]}}`} {
		if _, err := PrepareChange(t.Context(), f.db, Change{Changes: raw}, "omni", f.now); err == nil {
			t.Errorf("接受无效配置 %s", raw)
		}
	}
	task, err := PrepareChange(t.Context(), f.db, Change{Changes: `{"name":"每周例会","cadence":"weekly","localTime":"12:30","weekday":1,"workflow":{"event":"schedule","actions":[{"type":"agent"}]},"prompt":"整理下周会议"}`}, "omni", f.now)
	if err != nil || task.Engine != "omni" {
		t.Fatal(task, err)
	}
	_, err = ProposeChange(t.Context(), f.db, task, f.now, "turn", "Omni AI", func(*sql.Tx, string) error { return errors.New("simulate failure") })
	if err == nil {
		t.Fatal("来源记录失败仍然写入")
	}
	f.count("SELECT count(*) FROM agent_automations", 0)
}

func mustReadSchema(t *testing.T, db *sql.DB) string {
	t.Helper()
	help, err := (Inquiry{Section: "schema"}).Read(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	return help
}
func TestAutomationAssistantDirectory(t *testing.T) {
	f := flows(t)
	task := f.save(Workflow{Event: "received"})
	for kind := range directories {
		result, err := (Inquiry{Section: kind}).Read(t.Context(), f.db)
		if err != nil || kind == "tasks" && !strings.Contains(result, task.ID) {
			t.Error(kind, result, err)
		}
	}
	data, err := (Inquiry{Section: "task", TaskID: task.ID}).Read(t.Context(), f.db)
	if err != nil || !strings.Contains(data, `"event":"received"`) || strings.Contains(data, "ModelTarget") {
		t.Fatal(data, err)
	}
	help := mustReadSchema(t, f.db)
	for event := range eventTypes {
		if !strings.Contains(help, event+"=") {
			t.Fatal(event)
		}
	}
	if strings.Contains(help, "nextOffset=") {
		t.Fatal("事件清单和语法应可一次读取")
	}
}
