package mailproto

import (
	"slices"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/mailfolders/importpath"
)

type DiscoveredMailbox struct {
	Delimiter   string             `json:"delimiter"`
	RemoteName  string             `json:"remoteName"`
	LocalFolder string             `json:"localFolder"`
	NoSelect    bool               `json:"noSelect"`
	Attrs       []imap.MailboxAttr `json:"-"`
}

// DiscoverMailboxes 执行 IMAP LIST 并优先基于 RFC6154 Special-Use 映射到本地标准文件夹。
func DiscoverMailboxes(client *imapclient.Client) ([]DiscoveredMailbox, error) {
	opts := &imap.ListOptions{}
	if client.Caps().Has(imap.CapSpecialUse) || client.Caps().Has(imap.CapIMAP4rev2) {
		opts.ReturnSpecialUse = true
	}
	rawList, err := client.List("", "*", opts).Collect()
	if err != nil {
		rawList, err = client.List("", "*", nil).Collect()
		if err != nil {
			return nil, err
		}
	}

	assigned := make(map[string]bool)
	out := make([]DiscoveredMailbox, 0, len(rawList))

	// 第一轮：优先匹配 INBOX 与 RFC6154 Special-Use 属性
	for _, item := range rawList {
		noSelect := slices.Contains(item.Attrs, imap.MailboxAttrNoSelect) ||
			slices.Contains(item.Attrs, imap.MailboxAttrNonExistent)
		local := matchByAttr(item.Mailbox, item.Attrs)
		if local != "custom" && !noSelect && !assigned[local] {
			assigned[local] = true
		} else if local != "inbox" {
			local = "custom"
		}
		var delimiter string
		if item.Delim != 0 {
			delimiter = string(item.Delim)
		}
		out = append(out, DiscoveredMailbox{
			Delimiter:   delimiter,
			RemoteName:  item.Mailbox,
			LocalFolder: local,
			NoSelect:    noSelect,
			Attrs:       item.Attrs,
		})
	}

	// 第二轮：对尚未匹配到 Special-Use 的标准文件夹使用多语言名称回退
	for i := range out {
		if out[i].NoSelect || out[i].LocalFolder != "custom" || matchByAttr(out[i].RemoteName, out[i].Attrs) != "custom" {
			continue
		}
		// PST 中的 Sent、Trash 等目录是历史邮件，不能成为系统移动目标。
		if strings.HasPrefix(strings.ToLower(out[i].RemoteName), "outlook - ") {
			continue
		}
		fallback := matchByNameFallback(out[i].RemoteName)
		if fallback != "custom" && !assigned[fallback] {
			assigned[fallback] = true
			out[i].LocalFolder = fallback
		}
	}
	// 按本地导入时识别的别名补缺，不能覆盖服务器明确指定的目录或用户子目录。
	for i, box := range out {
		if box.NoSelect || box.LocalFolder != "custom" || matchByAttr(box.RemoteName, box.Attrs) != "custom" {
			continue
		}
		if alias := IMAPRootAlias(box.RemoteName); alias != "" && !assigned[alias] {
			out[i].LocalFolder = alias
			assigned[alias] = true
		}
	}
	return out, nil
}

func IMAPRootAlias(name string) string {
	role := importpath.MailboxRole(systemFolderName(name))
	// IMAP 收件箱固定为 INBOX，其他名称即使翻译为收件箱也属于用户目录。
	if role == "inbox" {
		return ""
	}
	return role
}

func matchByAttr(name string, attrs []imap.MailboxAttr) string {
	if strings.EqualFold(strings.TrimSpace(name), "INBOX") {
		return "inbox"
	}
	if slices.Contains(attrs, imap.MailboxAttrSent) {
		return "sent"
	}
	if slices.Contains(attrs, imap.MailboxAttrDrafts) {
		return "drafts"
	}
	if slices.Contains(attrs, imap.MailboxAttrArchive) || slices.Contains(attrs, imap.MailboxAttrAll) {
		return "archive"
	}
	if slices.Contains(attrs, imap.MailboxAttrJunk) {
		return "spam"
	}
	if slices.Contains(attrs, imap.MailboxAttrTrash) {
		return "trash"
	}
	return "custom"
}

// FolderForJMAPRole 优先采用 RFC JMAP 的 role，未知角色按内置多语言名称映射。
func FolderForJMAPRole(role, name string) string {
	switch role {
	case "inbox", "sent", "drafts", "archive", "trash":
		return role
	case "junk":
		return "spam"
	}
	if strings.EqualFold(strings.TrimSpace(name), "inbox") {
		return "inbox"
	}
	return matchByNameFallback(name)
}

func systemFolderName(remoteName string) string {
	norm := strings.ToLower(strings.TrimSpace(remoteName))
	// 只剥离常见的系统命名空间，避免把客户/Sent 等自定义子目录识别成系统文件夹。
	for _, prefix := range []string{"inbox.", "inbox/", "[gmail]/", "[google mail]/"} {
		if rest, ok := strings.CutPrefix(norm, prefix); ok {
			return rest
		}
	}
	return norm
}

func matchByNameFallback(remoteName string) string {
	switch systemFolderName(remoteName) {
	case "sent", "sent mail", "sent messages", "sent items", "sent-mail", "已发送", "已发送邮件", "已发邮件", "已发送的邮件", "寄件備份", "보낸편지함", "отправленные":
		return "sent"
	case "drafts", "draft", "草稿箱", "草稿", "임시보관함", "черновики":
		return "drafts"
	case "archive", "archives", "all mail", "归档", "存档", "归档邮件", "所有邮件", "보관함", "архив":
		return "archive"
	case "spam", "junk", "junk e-mail", "junk email", "junk mail", "bulk mail", "垃圾邮件", "垃圾邮件箱", "垃圾郵件", "스팸편지함", "спам":
		return "spam"
	case "trash", "deleted", "deleted messages", "deleted items", "已删除", "已删除的邮件", "已刪除郵件", "휴지통", "удаленные":
		return "trash"
	}
	return "custom"
}
