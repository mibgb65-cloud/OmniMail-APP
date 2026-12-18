package mailproto

import (
	"slices"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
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
		if out[i].NoSelect || out[i].LocalFolder != "custom" {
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
	// 部分邮箱使用“垃圾箱”和“已删除”。只用顶层别名补缺，不能覆盖明确的 Junk 或用户子目录。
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
	switch strings.TrimSpace(name) {
	case "垃圾箱":
		return "spam"
	case "回收站", "已删除邮件":
		return "trash"
	}
	return ""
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

func matchByNameFallback(remoteName string) string {
	norm := strings.ToLower(strings.TrimSpace(remoteName))
	// 取最后一级路径名兼容 INBOX.Sent / [Gmail]/Sent Mail
	leaf := norm
	for _, sep := range []string{"/", "."} {
		if idx := strings.LastIndex(leaf, sep); idx >= 0 && idx < len(leaf)-1 {
			leaf = leaf[idx+1:]
		}
	}
	switch leaf {
	case "sent", "sent mail", "sent messages", "sent items", "已发送", "보낸편지함", "отправленные":
		return "sent"
	case "drafts", "draft", "草稿箱", "草稿", "임시보관함", "черновики":
		return "drafts"
	case "archive", "all mail", "归档", "보관함", "архив":
		return "archive"
	case "spam", "junk", "junk e-mail", "bulk mail", "垃圾邮件", "스팸편지함", "спам":
		return "spam"
	case "trash", "deleted", "deleted messages", "deleted items", "已删除", "휴지통", "удаленные":
		return "trash"
	}
	return "custom"
}
