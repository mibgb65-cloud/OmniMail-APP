package storage

import (
	"database/sql"
	"time"
)

const chatPerfMigrationVersion = 16

const messageChatDigestDDL = `CREATE TABLE IF NOT EXISTS message_chat_digest (
	message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
	is_automated INTEGER NOT NULL DEFAULT 0,
	chat_preview TEXT NOT NULL DEFAULT '',
	rich_layout INTEGER NOT NULL DEFAULT 0,
	digest_ver INTEGER NOT NULL DEFAULT 1
) WITHOUT ROWID;`

const messageChatDigestUpdateTriggerDDL = `CREATE TRIGGER IF NOT EXISTS trg_msg_digest_au
AFTER UPDATE OF body_text, body_html_sanitized, raw_headers, sender_email, snippet ON messages
BEGIN
	DELETE FROM message_chat_digest WHERE message_id = NEW.id;
END;`

const chatRecentIndexDDL = `CREATE INDEX IF NOT EXISTS idx_msg_chat_recent
	ON messages(received_at, sent_at, folder, account_id, snooze_until, is_unread, is_starred, has_attachments, id);`
const folderCountsCoverIndexDDL = `CREATE INDEX IF NOT EXISTS idx_msg_counts_cover
	ON messages(account_id, folder, is_unread, is_starred);`
const mailboxRecentIndexDDL = `CREATE INDEX IF NOT EXISTS idx_msg_mb_recent
	ON messages(account_id, remote_mailbox_id, received_at DESC, remote_uid, is_unread, is_starred, id, thread_id);`
const chatPeerOverridesDDL = `CREATE TABLE IF NOT EXISTS chat_peer_overrides (
	peer_key TEXT PRIMARY KEY, kind TEXT NOT NULL, updated_at INTEGER NOT NULL
);`

const backfillCCParticipantsDDL = `INSERT OR IGNORE INTO message_participants(message_id, peer_email, peer_name, role)
	SELECT m.id, LOWER(TRIM(` + participantEmail + `)), COALESCE(TRIM(` + participantName + `), ''), 'cc'
	FROM messages m, json_each(CASE WHEN json_valid(m.cc_json) THEN m.cc_json ELSE '[]' END) j
	WHERE m.folder != 'drafts' AND INSTR(COALESCE(` + participantEmail + `, ''), '@') > 1;`

// v13 的更新触发器误读 To：先恢复误标的 To，再仅从当前 cc_json 重建 CC。
const restoreMisclassifiedTo = `UPDATE message_participants AS p SET role='to' WHERE p.role='cc' AND EXISTS (
	SELECT 1 FROM messages m, json_each(CASE WHEN json_valid(m.to_json) THEN m.to_json ELSE '[]' END) j
	WHERE m.id=p.message_id AND m.folder!='drafts' AND p.peer_email=LOWER(TRIM(` + participantEmail + `))
);`

func migrateChatPerf(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, stmt := range []string{
		messageChatDigestDDL, messageChatDigestUpdateTriggerDDL, chatPeerOverridesDDL,
		chatRecentIndexDDL, folderCountsCoverIndexDDL, mailboxRecentIndexDDL,
		`DROP TRIGGER IF EXISTS trg_msg_part_au;`, chatParticipantsUpdateTriggerDDL,
		`DROP TRIGGER IF EXISTS trg_msg_part_ai;`, chatParticipantsInsertTriggerDDL,
		restoreMisclassifiedTo, `DELETE FROM message_participants WHERE role='cc';`, backfillCCParticipantsDDL,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		chatPerfMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
