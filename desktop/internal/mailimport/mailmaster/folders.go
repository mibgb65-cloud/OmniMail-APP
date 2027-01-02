package mailmaster

import (
	"context"
	"strconv"
	"strings"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
)

type mailbox struct {
	parent, name string
	kind         int
}

type folders struct {
	validity  map[string]uint32
	paths     map[string]string
	preferred map[string]string
}

// 5.x 的 Mailbox.Id 可能是编码过的服务端名称。类型标明系统目录，
// 自定义文件夹通过 Parent 还原层级，不能把内部 ID 当作文件夹名。
func (s *store) folders(ctx context.Context) folders {
	result := folders{validity: map[string]uint32{}, paths: map[string]string{}, preferred: map[string]string{}}
	cols, err := s.columns(ctx, "Mailbox")
	if err != nil || !cols["id"] || !cols["displayname"] {
		return result
	}
	rows, err := s.mail.QueryContext(ctx, `SELECT Id,DisplayName,`+cols.optional("Parent")+", "+cols.integer("Type")+", "+cols.optional("UidValid")+" FROM Mailbox LIMIT 10000")
	if err != nil {
		return result
	}
	boxes := map[string]mailbox{}
	for rows.Next() {
		var id, stamp string
		var b mailbox
		if rows.Scan(&id, &b.name, &b.parent, &b.kind, &stamp) == nil && id != "" {
			boxes[id] = b
			if v, err := strconv.ParseUint(stamp, 10, 32); err == nil {
				result.validity[id] = uint32(v)
			}
		}
	}
	rows.Close()
	for id := range boxes {
		result.paths[id] = mailboxPath(boxes, id)
	}
	// 邮箱大师同时保存系统文件夹和用户文件夹的副本。优先采用用户整理后的路径。
	copies, err := s.mail.QueryContext(ctx, `SELECT MessageId,Mailbox FROM MailMeta WHERE length(MessageId) BETWEEN 1 AND 900
 AND coalesce(Deleted,0)=0 ORDER BY LocalId`)
	if err != nil {
		return result
	}
	defer copies.Close()
	for copies.Next() {
		var raw, id string
		if copies.Scan(&raw, &id) != nil {
			continue
		}
		path := result.paths[id]
		if path == "" || importpath.Role(path) != "" {
			continue
		}
		key := strings.ToLower(mailproto.ArchiveMessageID(raw))
		if key != "" && result.preferred[key] == "" {
			result.preferred[key] = path
		}
	}
	return result
}

func (f folders) path(m metadata) string {
	if p := f.preferred[strings.ToLower(m.stableID())]; p != "" {
		return p
	}
	if p := f.paths[m.folder]; p != "" {
		return p
	}
	if role := importpath.Role(m.folder); role != "" {
		return importpath.Name(role)
	}
	return "INBOX"
}

func mailboxPath(boxes map[string]mailbox, id string) string {
	standard := map[int]string{1: "INBOX", 2: "Drafts", 3: "Sent", 4: "Trash", 5: "Junk", -10: "Drafts"}
	seen := map[string]bool{}
	var path string
	for id != "" {
		if seen[id] || len(seen) >= 64 {
			return ""
		}
		seen[id] = true
		b, ok := boxes[id]
		if !ok {
			break
		}
		name := importpath.Segment(b.name)
		if role := standard[b.kind]; role != "" {
			name = role
			b.parent = ""
		} else if b.kind < 0 {
			break
		}
		if name != "" {
			if path != "" {
				name += "/" + path
			}
			path = name
		}
		id = b.parent
	}
	return importpath.Clean(path)
}
