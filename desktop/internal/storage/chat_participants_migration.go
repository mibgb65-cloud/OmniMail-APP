package storage

import (
	"database/sql"
	"strings"
	"time"
)

const chatParticipantsMigrationVersion = 13

const chatParticipantsTableDDL = `CREATE TABLE IF NOT EXISTS message_participants (
	message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
	peer_email TEXT NOT NULL COLLATE NOCASE,
	peer_name  TEXT NOT NULL DEFAULT '',
	role       TEXT NOT NULL,
	PRIMARY KEY (message_id, peer_email)
);`

const chatParticipantsIdxPeerDDL = `CREATE INDEX IF NOT EXISTS idx_msg_part_peer ON message_participants(peer_email, message_id);`

const chatParticipantsIdxMsgDDL = `CREATE INDEX IF NOT EXISTS idx_msg_part_msg ON message_participants(message_id);`

const chatParticipantsInsertTriggerDDL = `CREATE TRIGGER IF NOT EXISTS trg_msg_part_ai
AFTER INSERT ON messages
WHEN NEW.folder NOT IN ('drafts')
BEGIN
	INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT NEW.id, LOWER(TRIM(NEW.sender_email)), TRIM(NEW.sender_name), 'from'
	WHERE INSTR(NEW.sender_email, '@') > 1;

	INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT NEW.id, LOWER(TRIM(json_extract(j.value, '$.email'))), COALESCE(TRIM(json_extract(j.value, '$.name')), ''), 'to'
	FROM json_each(CASE WHEN json_valid(NEW.to_json) THEN NEW.to_json ELSE '[]' END) j
	WHERE INSTR(COALESCE(json_extract(j.value, '$.email'), ''), '@') > 1;

	INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT NEW.id, LOWER(TRIM(json_extract(j.value, '$.email'))), COALESCE(TRIM(json_extract(j.value, '$.name')), ''), 'cc'
	FROM json_each(CASE WHEN json_valid(NEW.cc_json) THEN NEW.cc_json ELSE '[]' END) j
	WHERE INSTR(COALESCE(json_extract(j.value, '$.email'), ''), '@') > 1;
END;`

const chatParticipantsUpdateTriggerDDL = `CREATE TRIGGER IF NOT EXISTS trg_msg_part_au
AFTER UPDATE OF folder, sender_email, sender_name, to_json, cc_json ON messages
BEGIN
	DELETE FROM message_participants WHERE message_id = NEW.id;

	INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT NEW.id, LOWER(TRIM(NEW.sender_email)), TRIM(NEW.sender_name), 'from'
	WHERE NEW.folder NOT IN ('drafts') AND INSTR(NEW.sender_email, '@') > 1;

	INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT NEW.id, LOWER(TRIM(json_extract(j.value, '$.email'))), COALESCE(TRIM(json_extract(j.value, '$.name')), ''), 'to'
	FROM json_each(CASE WHEN NEW.folder NOT IN ('drafts') AND json_valid(NEW.to_json) THEN NEW.to_json ELSE '[]' END) j
	WHERE INSTR(COALESCE(json_extract(j.value, '$.email'), ''), '@') > 1;

	INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT NEW.id, LOWER(TRIM(json_extract(j.value, '$.email'))), COALESCE(TRIM(json_extract(j.value, '$.name')), ''), 'cc'
	FROM json_each(CASE WHEN NEW.folder NOT IN ('drafts') AND json_valid(NEW.cc_json) THEN NEW.to_json ELSE '[]' END) j
	WHERE INSTR(COALESCE(json_extract(j.value, '$.email'), ''), '@') > 1;
END;`

func migrateChatParticipants(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmts := []string{chatParticipantsTableDDL, chatParticipantsIdxPeerDDL, chatParticipantsIdxMsgDDL}
	if hasMessagesParticipantCols(tx) {
		stmts = append(stmts,
			chatParticipantsInsertTriggerDDL,
			chatParticipantsUpdateTriggerDDL,
			`INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
			 SELECT m.id, LOWER(TRIM(m.sender_email)), TRIM(m.sender_name), 'from'
			 FROM messages m WHERE m.folder NOT IN ('drafts') AND INSTR(m.sender_email, '@') > 1`,
			`INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
			 SELECT m.id, LOWER(TRIM(json_extract(j.value, '$.email'))), COALESCE(TRIM(json_extract(j.value, '$.name')), ''), 'to'
			 FROM messages m, json_each(CASE WHEN json_valid(m.to_json) THEN m.to_json ELSE '[]' END) j
			 WHERE m.folder NOT IN ('drafts') AND INSTR(COALESCE(json_extract(j.value, '$.email'), ''), '@') > 1`,
			`INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
			 SELECT m.id, LOWER(TRIM(json_extract(j.value, '$.email'))), COALESCE(TRIM(json_extract(j.value, '$.name')), ''), 'cc'
			 FROM messages m, json_each(CASE WHEN json_valid(m.cc_json) THEN m.cc_json ELSE '[]' END) j
			 WHERE m.folder NOT IN ('drafts') AND INSTR(COALESCE(json_extract(j.value, '$.email'), ''), '@') > 1`,
		)
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		chatParticipantsMigrationVersion,
		time.Now().UnixMilli(),
	); err != nil {
		return err
	}
	return tx.Commit()
}

func hasMessagesParticipantCols(tx *sql.Tx) bool {
	rows, err := tx.Query(`PRAGMA table_info(messages)`)
	if err != nil {
		return false
	}
	defer rows.Close()
	cols := make(map[string]bool)
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk) == nil {
			cols[strings.ToLower(name)] = true
		}
	}
	return cols["sender_email"] && cols["sender_name"] && cols["to_json"] && cols["cc_json"]
}
