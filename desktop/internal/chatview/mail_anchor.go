package chatview

import (
	"context"
	"database/sql"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailsignal"
)

type MailConversationAnchor struct {
	PeerKey string `json:"peerKey"`
	Kind    string `json:"kind"`
	Folder  string `json:"folder"`
}

func ResolveMailConversation(ctx context.Context, db *sql.DB, mailID string) (MailConversationAnchor, error) {
	mailID = strings.TrimSpace(mailID)
	if mailID == "" || len(mailID) > 512 {
		return MailConversationAnchor{}, apperr.New(apperr.CodeInvalidInput, "邮件标识无效")
	}
	r := rawChatMsg{id: mailID}
	var automated, digestVer int
	var rawHeaders string
	err := db.QueryRowContext(ctx, `SELECT m.account_id,m.thread_id,m.folder,m.sender_name,m.sender_email,m.to_json,m.cc_json,
		COALESCE(d.is_automated,0),COALESCE(d.digest_ver,0),m.raw_headers FROM messages m
		LEFT JOIN message_chat_digest d ON d.message_id=m.id WHERE m.id=?`, mailID).
		Scan(&r.accountID, &r.threadID, &r.folder, &r.senderName, &r.senderEmail, &r.toJSON, &r.ccJSON,
			&automated, &digestVer, &rawHeaders)
	if err != nil {
		return MailConversationAnchor{}, err
	}
	r.autoSignal = automated != 0
	if digestVer != mailsignal.DigestVersion {
		r.autoSignal = mailsignal.ComputeDigest(r.senderEmail, "", rawHeaders, "", "").IsAutomated
	}
	match := classifyMessage(loadIdentityIndex(db), r)
	return MailConversationAnchor{PeerKey: match.peerKey, Kind: match.kind, Folder: r.folder}, nil
}
