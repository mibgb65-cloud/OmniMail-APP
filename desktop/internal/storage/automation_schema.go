package storage

import "database/sql"

// ensureAutomationSchema 建齐自动化表、索引与触发器，供 v40 初始化与旧结构修复复用。
func ensureAutomationSchema(tx *sql.Tx) error {
	_, err := tx.Exec(`
 CREATE TABLE IF NOT EXISTS automation_specs(
 task_id TEXT PRIMARY KEY REFERENCES agent_automations(id) ON DELETE CASCADE,
 event TEXT NOT NULL, spec TEXT NOT NULL CHECK(json_valid(spec)), start_at INTEGER NOT NULL,
 scan_at INTEGER NOT NULL DEFAULT 0, dirty INTEGER NOT NULL DEFAULT 1, above INTEGER NOT NULL DEFAULT 0);
 CREATE INDEX IF NOT EXISTS idx_automation_event ON automation_specs(event);
 CREATE TABLE IF NOT EXISTS automation_events(
 id INTEGER PRIMARY KEY AUTOINCREMENT, task_id TEXT NOT NULL REFERENCES automation_specs(task_id) ON DELETE CASCADE,
 event TEXT NOT NULL, object_id TEXT NOT NULL, account TEXT NOT NULL DEFAULT '',
 value TEXT NOT NULL DEFAULT '', previous TEXT NOT NULL DEFAULT '', occurred INTEGER NOT NULL);
 CREATE INDEX IF NOT EXISTS idx_automation_events_task ON automation_events(task_id);
 CREATE TABLE IF NOT EXISTS automation_context(
 run_id INTEGER PRIMARY KEY REFERENCES agent_automation_runs(id) ON DELETE CASCADE,
 event TEXT NOT NULL, due INTEGER NOT NULL, refs TEXT NOT NULL CHECK(json_valid(refs)),
 detail TEXT NOT NULL);
 CREATE INDEX IF NOT EXISTS idx_automation_due ON automation_context(due);
 CREATE TABLE IF NOT EXISTS automation_drafts(draft_id TEXT PRIMARY KEY REFERENCES drafts(id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED);
 CREATE TABLE IF NOT EXISTS automation_sent_files(message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE, files TEXT NOT NULL CHECK(json_valid(files)));
 CREATE TABLE IF NOT EXISTS automation_filed(message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE);
 CREATE TABLE IF NOT EXISTS automation_quiet(reason TEXT PRIMARY KEY);
 CREATE TABLE IF NOT EXISTS automation_once(task_id TEXT NOT NULL REFERENCES agent_automations(id) ON DELETE CASCADE,
 identity TEXT NOT NULL,PRIMARY KEY(task_id,identity)) WITHOUT ROWID;
 CREATE TABLE IF NOT EXISTS automation_matches(task_id TEXT NOT NULL REFERENCES automation_specs(task_id) ON DELETE CASCADE,
 object_id TEXT NOT NULL, stamp TEXT NOT NULL, PRIMARY KEY(task_id,object_id)) WITHOUT ROWID;

 `)
	if err != nil {
		return err
	}
	if ok, err := txHasAllColumns(tx, "rule_hit_logs", "message_id", "rule_id"); err != nil {
		return err
	} else if ok {
		// 七天命中统计会定期清理。自动化使用随邮件或规则一起删除的关联。
		if _, err = tx.Exec(` CREATE TABLE IF NOT EXISTS automation_rule_hits(
 message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
 rule_id TEXT NOT NULL REFERENCES inbox_rules(id) ON DELETE CASCADE,
 PRIMARY KEY(message_id,rule_id)) WITHOUT ROWID;
 CREATE INDEX IF NOT EXISTS idx_automation_rule ON automation_rule_hits(rule_id,message_id);
 INSERT OR IGNORE INTO automation_rule_hits(message_id,rule_id)
        SELECT h.message_id,h.rule_id FROM rule_hit_logs h JOIN messages m ON m.id=h.message_id JOIN inbox_rules r ON r.id=h.rule_id;
        CREATE TRIGGER IF NOT EXISTS automation_record_hit AFTER INSERT ON rule_hit_logs
        WHEN EXISTS (SELECT 1 FROM messages WHERE id=NEW.message_id)
        BEGIN
          INSERT INTO automation_rule_hits(message_id,rule_id) VALUES(NEW.message_id,NEW.rule_id) ON CONFLICT DO NOTHING;
        END;`); err != nil {
			return err
		}
	}
	if err := installThresholdChanges(tx); err != nil {
		return err
	}
	for _, h := range workflowHooks() {
		ok, err := txHasAllColumns(tx, h.table, h.columns...)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if _, err := tx.Exec(h.sql()); err != nil {
			return err
		}
	}
	return nil
}
