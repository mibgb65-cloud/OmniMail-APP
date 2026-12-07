package chatview

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/search"
	"omnimail/internal/security"
)

func GetBubbleHTML(db *sql.DB, mailID string, blockRemoteImages bool) (ChatBubbleHTMLDTO, error) {
	id := strings.TrimSpace(mailID)
	if id == "" || len(mailID) > 4096 || strings.ContainsRune(id, 0) {
		return ChatBubbleHTMLDTO{}, apperr.New(apperr.CodeInvalidInput, "邮件标识无效")
	}
	var html, sec string
	var hasRemote, allowed bool
	err := db.QueryRow(`SELECT body_html_sanitized,security_json,has_remote_images,remote_images_allowed
		FROM messages WHERE id=?`, id).Scan(&html, &sec, &hasRemote, &allowed)
	if errors.Is(err, sql.ErrNoRows) {
		return ChatBubbleHTMLDTO{}, apperr.New(apperr.CodeNotFound, "未找到对应邮件")
	}
	if err != nil {
		return ChatBubbleHTMLDTO{}, err
	}
	allow := chatAllowsRemote(blockRemoteImages, allowed, parseBubbleWarning(sec))
	return ChatBubbleHTMLDTO{MailID: id, BodyHTML: renderChatBubbleHTML(id, html, allow),
		HasRemoteImages: hasRemote, RemoteImagesAllowed: allow}, nil
}

func parseBubbleWarning(raw string) *search.SecurityWarningDTO {
	var warning search.SecurityWarningDTO
	if raw != "" && json.Unmarshal([]byte(raw), &warning) == nil && warning.Level != "" {
		return &warning
	}
	return nil
}

func chatAllowsRemote(blockRemoteImages, messageAllows bool, warning *search.SecurityWarningDTO) bool {
	return (!blockRemoteImages || messageAllows) && (warning == nil || warning.Level != "danger")
}

func renderChatBubbleHTML(mailID, bodyHTML string, allowRemote bool) string {
	html := security.RewriteLegacyColorSchemeHTML(bodyHTML)
	if allowRemote && html != "" {
		html = security.RestoreRemoteImagesProxied(html, mailID)
	}
	return html
}
