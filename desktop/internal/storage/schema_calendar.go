package storage

const draftsTableDDL = `CREATE TABLE IF NOT EXISTS drafts (
	id               TEXT PRIMARY KEY,
	account_id       TEXT NOT NULL,
	mode             TEXT NOT NULL DEFAULT 'new',
	reply_to_mail_id TEXT NOT NULL DEFAULT '',
	locked_account   INTEGER NOT NULL DEFAULT 0,
	to_json          TEXT NOT NULL DEFAULT '[]',
	cc_json          TEXT NOT NULL DEFAULT '[]',
	bcc_json         TEXT NOT NULL DEFAULT '[]',
	subject          TEXT NOT NULL DEFAULT '',
	body_text        TEXT NOT NULL DEFAULT '',
	body_html        TEXT NOT NULL DEFAULT '',
	attachments_json TEXT NOT NULL DEFAULT '[]',
	calendar_invite_json TEXT NOT NULL DEFAULT '',
	scheduled_at     INTEGER NOT NULL DEFAULT 0,
	updated_at       INTEGER NOT NULL
);`

const calendarEventsTableDDL = `CREATE TABLE IF NOT EXISTS calendar_events (
	uid         TEXT NOT NULL,
	account_id  TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
	message_id  TEXT NOT NULL DEFAULT '',
	title       TEXT NOT NULL DEFAULT '',
	start_at    INTEGER NOT NULL,
	end_at      INTEGER NOT NULL,
	rsvp_status TEXT NOT NULL DEFAULT 'pending',
	organizer_name TEXT NOT NULL DEFAULT '',
	organizer_email TEXT NOT NULL DEFAULT '',
	location TEXT NOT NULL DEFAULT '',
	meeting_link TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	is_all_day INTEGER NOT NULL DEFAULT 0,
	timezone TEXT NOT NULL DEFAULT '',
	sequence INTEGER NOT NULL DEFAULT 0,
	method TEXT NOT NULL DEFAULT 'REQUEST',
	source TEXT NOT NULL DEFAULT 'ics',
	attendees_json TEXT NOT NULL DEFAULT '[]',
	prev_start_at INTEGER NOT NULL DEFAULT 0,
	prev_end_at INTEGER NOT NULL DEFAULT 0,
	reminded_at INTEGER NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (uid, account_id)
);`
