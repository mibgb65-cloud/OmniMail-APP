package mailproto

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode"

	"github.com/emersion/go-message/mail"
)

// ArchiveMessageID 保留能被 MIME 解析器读回的标识。不同客户端保存了同一非标准标识时，
// 使用一致的替代值判重，避免每次重建 MIME 都因随机分隔符产生新邮件。
func ArchiveMessageID(value string) string {
	id := strings.Trim(strings.TrimSpace(value), "<>")
	if id == "" || len(id) > 900 || strings.ContainsAny(id, "<>") || strings.IndexFunc(id, unicode.IsControl) >= 0 {
		return ""
	}
	var h mail.Header
	h.SetMessageID(id)
	if parsed, err := h.MessageID(); err == nil && parsed == id {
		return id
	}
	if len(id) < 8 || strings.IndexFunc(id, unicode.IsSpace) >= 0 {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.ToLower(id)))
	return fmt.Sprintf("archive.%x@omnimail.invalid", sum[:16])
}
