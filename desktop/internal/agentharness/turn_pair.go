package agentharness

import "database/sql"

func BeginTurn(db *sql.DB, sessionID, skillID, prompt string) (user, assistant AgentTurnDTO, err error) {
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	user, assistant, err = BeginTurnTx(tx, sessionID, skillID, prompt)
	if err == nil {
		err = tx.Commit()
	}
	return
}

func BeginTurnTx(tx *sql.Tx, sessionID, skillID, prompt string) (user, assistant AgentTurnDTO, err error) {
	user, err = insertTurn(tx, AgentTurnDTO{SessionID: sessionID, Role: "user", SkillID: skillID, Content: prompt, Status: "completed"})
	if err != nil {
		return
	}
	assistant, err = insertTurn(tx, AgentTurnDTO{SessionID: sessionID, Role: "assistant", SkillID: skillID, Status: "running"})
	return
}
