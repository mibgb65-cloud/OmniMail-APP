package storage

import "testing"

func TestAutomationPreviewRevisionUpgrade(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	_, err = db.Exec(`DELETE FROM schema_migrations WHERE version=53;
 ALTER TABLE automation_execution DROP COLUMN config_revision;
 DROP TRIGGER automation_snapshot;
 INSERT INTO agent_automations(id,name,prompt,cadence,local_time,local_date,weekday,account_id,sender,subject,enabled,revision,next_at,updated_at)
 VALUES('task','test','read','daily','08:00','',0,'','','',0,7,0,1);
 INSERT INTO automation_execution(task_id,engine,options) VALUES('task','omni','{"access":"read"}');`)
	if err != nil {
		t.Fatal(err)
	}
	if err = RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE agent_automations SET revision=8;
 INSERT INTO agent_automation_runs(task_id,trigger_key,queued_at,status) VALUES('task','test',42,'skipped')`); err != nil {
		t.Fatal(err)
	}
	if err = RunMigrations(db); err != nil {
		t.Fatal(err)
	}
	var config, revision, finished int
	var access string
	err = db.QueryRow(`SELECT config_revision,json_extract(options,'$.access'),revision,finished FROM automation_execution,automation_activity WHERE task_id='task'`).Scan(&config, &access, &revision, &finished)
	if err != nil || config != 7 || revision != 8 || finished != 42 || access != "read" {
		t.Fatalf("迁移后版本、授权或执行快照有误 %d %s %d %d %v", config, access, revision, finished, err)
	}
	assertIntegrity(t, db)
}
