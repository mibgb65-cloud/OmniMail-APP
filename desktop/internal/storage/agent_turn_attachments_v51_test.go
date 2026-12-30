package storage

import "testing"

func TestAgentTurnAttachmentsMigration(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer CheckpointAndClose(db)
	if !hasMigrationVersion(db, agentTurnAttachmentsVersion) {
		t.Fatal("缺少用户消息附件迁移")
	}
	if !legacyHasColumn(t, db, "agent_turns", "attachments_json") {
		t.Fatal("agent_turns 缺少 attachments_json 列")
	}
	if _, err := db.Exec(`INSERT INTO agent_sessions(id,engine,title,created_at,updated_at) VALUES('s','codex','会话',1,1);
		INSERT INTO agent_turns(id,session_id,role,content,created_at) VALUES('t','s','user','你好',1)`); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := db.QueryRow(`SELECT attachments_json FROM agent_turns WHERE id='t'`).Scan(&raw); err != nil || raw != "[]" {
		t.Fatalf("附件默认值异常: %q %v", raw, err)
	}
}
