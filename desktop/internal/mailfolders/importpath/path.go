// Package importpath 将客户端的文件夹名称转换成与邮件协议无关的目录层级。
package importpath

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode"
)

// Role 只匹配一个完整的顶层名称，客户/已发送仍是客户的子文件夹。
func Role(name string) string {
	// 历史待发邮件按草稿保存，线上发件箱不能用作上传目标。
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "outbox", "unsent messages", "posta in uscita", "发件箱", "待发送", "寄件匣":
		return "drafts"
	}
	return MailboxRole(name)
}

// MailboxRole 识别客户端与服务器共用的系统文件夹名。
func MailboxRole(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "inbox", "in box", "posta in arrivo", "posteingang", "bandeja de entrada", "boîte de réception", "received", "收件箱", "收件夹", "收信箱", "收件匣", "收信匣", "받은편지함", "входящие":
		return "inbox"
	case "sent", "sent items", "posta inviata", "gesendete elemente", "enviados", "éléments envoyés", "sent mail", "sent messages", "sent-mail", "已发送", "已发送邮件", "已发邮件", "已发出", "已发送的邮件", "已发信", "已傳送", "寄件備份", "보낸편지함", "отправленные":
		return "sent"
	case "drafts", "draft", "草稿箱", "bozze", "entwürfe", "borradores", "brouillons", "草稿", "임시보관함", "черновики":
		return "drafts"
	case "junk", "junk email", "posta indesiderata", "junk-e-mail", "correo no deseado", "junk e-mail", "junk mail", "spam", "bulk mail", "垃圾邮件", "垃圾箱", "垃圾郵件", "垃圾邮件箱", "스팸편지함", "спам":
		return "spam"
	case "trash", "deleted", "posta eliminata", "gelöschte elemente", "éléments supprimés", "elementos eliminados", "deleted messages", "deleted items", "bin", "回收站", "已删除", "已删除邮件", "已删除的邮件", "已刪除", "已刪除郵件", "휴지통", "удаленные":
		return "trash"
	case "archives", "archive", "all mail", "归档", "已归档", "归档邮件", "封存", "所有邮件", "全部邮件", "存档", "보관함", "архив":
		return "archive"
	}
	return ""
}

func Name(role string) string {
	switch role {
	case "inbox":
		return "INBOX"
	case "sent":
		return "Sent"
	case "drafts":
		return "Drafts"
	case "spam":
		return "Junk"
	case "trash":
		return "Trash"
	case "archive":
		return "Archive"
	}
	return ""
}

func POPContainer(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "pop", "pop3", "local folders", "本地文件夹":
		return true
	}
	return false
}

func Clean(path string) string {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
	for len(parts) > 1 {
		first := strings.ToLower(strings.TrimSpace(parts[0]))
		if POPContainer(first) {
			parts = parts[1:]
			continue
		}
		switch first {
		case "top of personal folders", "top of outlook data file", "ipm_subtree", "ipm subtree", "个人文件夹顶层", "outlook 数据文件顶层",
			"[gmail]", "[google mail]":
			parts = parts[1:]
			continue
		case "inbox":
			// 一些 IMAP 服务器用 INBOX 作为系统文件夹的命名空间。
			if Role(parts[1]) != "" {
				parts = parts[1:]
				continue
			}
		}
		break
	}
	var clean []string
	for _, part := range parts {
		name := Segment(part)
		if name != "" {
			clean = append(clean, name)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	if role := Role(clean[0]); role != "" {
		clean[0] = Name(role)
	}
	return strings.Join(clean, "/")
}

func Segment(value string) string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		switch r {
		case '*':
			return '＊'
		case '%':
			return '％'
		case '/':
			return '／'
		case '\\':
			return '＼'
		}
		return r
	}, strings.TrimSpace(value))
	if name == "." || name == ".." {
		return ""
	}
	if runes := []rune(name); len(runes) > 100 {
		sum := sha256.Sum256([]byte(name))
		return fmt.Sprintf("%s (%x)", string(runes[:88]), sum[:4])
	}
	return name
}
