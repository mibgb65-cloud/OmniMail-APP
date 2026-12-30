package agentharness

import "database/sql"

func BeginTurn(db *sql.DB, sessionID, skillID, prompt string, attachments []AgentUploadAttachment) (user, assistant AgentTurnDTO, err error) {
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	user, assistant, err = BeginTurnTx(tx, sessionID, skillID, prompt, attachments)
	if err == nil {
		err = tx.Commit()
	}
	return
}

func BeginTurnTx(tx *sql.Tx, sessionID, skillID, prompt string, attachments []AgentUploadAttachment) (user, assistant AgentTurnDTO, err error) {
	user, err = insertTurn(tx, AgentTurnDTO{SessionID: sessionID, Role: "user", SkillID: skillID, Content: prompt, Attachments: attachments, Status: "completed"})
	if err != nil {
		return
	}
	assistant, err = insertTurn(tx, AgentTurnDTO{SessionID: sessionID, Role: "assistant", SkillID: skillID, Status: "running"})
	return
}
