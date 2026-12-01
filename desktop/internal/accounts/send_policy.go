package accounts

import (
	"database/sql"
	"errors"

	"omnimail/internal/apperr"
)

type SendMode string

const (
	SendSMTP        SendMode = "smtp"
	SendGraph       SendMode = "graph"
	SendJMAP        SendMode = "jmap"
	SendGmailAPI    SendMode = "gmail_api"
	SendReceiveOnly SendMode = "receive-only"
)

func ReceiveOnlyError() error {
	return apperr.New(apperr.CodeReceiveOnly, "此邮箱目前仅能收件，无法发送。请改用其他发件账号，或在邮箱服务商网页端发送。")
}

func GetSendMode(db *sql.DB, accountID string) (SendMode, error) {
	var mode SendMode
	if err := db.QueryRow(`SELECT send_mode FROM accounts WHERE id=?`, accountID).Scan(&mode); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", apperr.New(apperr.CodeNotFound, "未找到指定的邮箱账户")
		}
		return "", err
	}
	return mode, nil
}
