package storage

import "testing"

func TestAgentHarnessV20MigrationFromV19AndCascade(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, stmt := range []string{
		// 重建 v19 样本前，先按依赖顺序移除后续版本创建的任务表。
		`DROP TABLE IF EXISTS omni_proposals`,
		`DROP TABLE IF EXISTS omni_actions`,
		`DROP TABLE IF EXISTS omni_steps`,
		`DROP TABLE IF EXISTS omni_runs`,
		`DROP TABLE IF EXISTS omni_models`,
		`DELETE FROM schema_migrations WHERE version IN (39,43)`,
		`DROP TABLE IF EXISTS agent_turns`,
		`DROP TABLE IF EXISTS agent_sessions`,
		`DELETE FROM schema_migrations WHERE version = 20`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	if hasMigrationVersion(db, agentHarnessMigrationVersion) {
		t.Fatal("预期回退到 v19 后不包含 v20 迁移记录")
	}

	// 验证重复执行幂等性
	for range 3 {
		if err := RunMigrations(db); err != nil {
			t.Fatalf("执行 v20 迁移失败: %v", err)
		}
	}
	if !hasMigrationVersion(db, agentHarnessMigrationVersion) {
		t.Fatal("未写入 agentHarnessMigrationVersion = 20")
	}

	var idxCount int
	if err := db.QueryRow(`SELECT count(*) FROM pragma_index_list('agent_turns') WHERE name='idx_agent_turns_session'`).
		Scan(&idxCount); err != nil || idxCount != 1 {
		t.Fatalf("缺少 idx_agent_turns_session 索引: count=%d err=%v", idxCount, err)
	}

	// 验证默认列值与外键级联删除
	if _, err := db.Exec(`INSERT INTO agent_sessions(id, engine, title, created_at, updated_at) VALUES ('sess-1', 'codex', '报价核对', 100, 200)`); err != nil {
		t.Fatalf("写入 agent_sessions 失败: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO agent_turns(id, session_id, role, content, created_at) VALUES ('turn-1', 'sess-1', 'user', '你好', 101)`); err != nil {
		t.Fatalf("写入 agent_turns 失败: %v", err)
	}

	var remoteSess, kbDir, skillID, reasoning, tracesJSON, status string
	if err := db.QueryRow(`SELECT s.remote_session_id, s.kb_dir, t.skill_id, t.reasoning_text, t.tool_traces_json, t.status
		FROM agent_sessions s JOIN agent_turns t ON t.session_id = s.id WHERE s.id = 'sess-1'`).
		Scan(&remoteSess, &kbDir, &skillID, &reasoning, &tracesJSON, &status); err != nil {
		t.Fatalf("读取联合记录失败: %v", err)
	}
	if remoteSess != "" || kbDir != "" || skillID != "" || reasoning != "" || tracesJSON != "[]" || status != "completed" {
		t.Fatalf("默认值不符合规范: remote=%q kb=%q skill=%q reasoning=%q traces=%q status=%q",
			remoteSess, kbDir, skillID, reasoning, tracesJSON, status)
	}

	// 验证外键约束：不存在的 session_id 必须拒绝插入
	if _, err := db.Exec(`INSERT INTO agent_turns(id, session_id, role, content, created_at) VALUES ('turn-orphan', 'missing', 'user', 'x', 102)`); err == nil {
		t.Fatal("预期外键约束拦截孤儿 agent_turns 插入")
	}

	// 验证删除会话自动级联清理关联 turns
	if _, err := db.Exec(`DELETE FROM agent_sessions WHERE id = 'sess-1'`); err != nil {
		t.Fatalf("删除会话失败: %v", err)
	}
	var turnCount int
	if err := db.QueryRow(`SELECT count(*) FROM agent_turns WHERE session_id = 'sess-1'`).Scan(&turnCount); err != nil || turnCount != 0 {
		t.Fatalf("外键级联删除未生效: remaining=%d err=%v", turnCount, err)
	}
}
