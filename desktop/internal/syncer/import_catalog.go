package syncer

import (
	"slices"
	"strings"
	"unicode"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
)

type pstFolder struct {
	id, path, bound, remote, cloud string
	missing                        []string
	messages                       []pstMessage
}

type importCatalog struct {
	delimiter string
	names     map[string]mailproto.DiscoveredMailbox
	folded    map[string]string
	roles     map[string]string
}

func newImportCatalog(boxes []mailproto.DiscoveredMailbox) importCatalog {
	c := importCatalog{names: map[string]mailproto.DiscoveredMailbox{}, roles: map[string]string{}, folded: map[string]string{}}
	for _, b := range boxes {
		if b.LocalFolder == "inbox" {
			c.delimiter = b.Delimiter
		}
		if !b.NoSelect && mailfolders.IsStandardTarget(b.LocalFolder) {
			c.roles[b.LocalFolder] = b.RemoteName
		}
		c.names[b.RemoteName] = b
		key := strings.ToLower(b.RemoteName)
		if _, exists := c.folded[key]; exists {
			c.folded[key] = ""
		} else {
			c.folded[key] = b.RemoteName
		}
	}
	return c
}

func pstRemotePath(path, delim string) string {
	if path == "" || strings.IndexFunc(path, unicode.IsControl) >= 0 || strings.ContainsAny(path, "*%\\") {
		return ""
	}
	if delim == "" && strings.Contains(path, "/") {
		return ""
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part == "" || part == "." || part == ".." {
			return ""
		}
		if delim == "." {
			parts[i] = strings.ReplaceAll(part, ".", "．")
		} else if delim != "" && strings.Contains(part, delim) {
			return ""
		}
	}
	remote := strings.Join(parts, delim)
	if len(remote) > 1024 {
		return ""
	}
	return remote
}

// 系统目录以当前服务器的 SPECIAL-USE / LIST 为准。仅替换第一层，其下同名目录仍是子目录。
func (c importCatalog) match(folder *pstFolder) (string, []string) {
	if _, exists := c.roles["inbox"]; !exists {
		return "", nil
	}
	// 用户已选中具体的线上目录时，保留它的确切路径，即使它也叫 Sent。
	if box, ok := c.names[folder.bound]; folder.bound != "" && ok {
		if box.NoSelect || box.LocalFolder != "custom" {
			return "", nil
		}
		return folder.bound, nil
	}
	var missing []string
	var name string
	parts := strings.Split(folder.path, "/")
	if len(parts) > 1 && c.delimiter == "" {
		return "", nil
	}
	for i, part := range parts {
		segment := pstRemotePath(part, c.delimiter)
		if segment == "" {
			return "", nil
		}
		if i == 0 {
			name = segment
			if system := c.roles[importpath.Role(part)]; system != "" && folder.bound == "" {
				name = system
			}
		} else {
			name += c.delimiter + segment
		}
		if len(name) > 1024 {
			return "", nil
		}
		box, ok := c.names[name]
		if !ok {
			if found, exists := c.folded[strings.ToLower(name)]; exists {
				if found == "" {
					return "", nil
				}
				name, box, ok = found, c.names[found], true
			}
		}
		if !ok {
			missing = append(missing, name)
			continue
		}
		// 例如某个名为 Sent 的目录被服务器明确标为回收站，不能按字面名称投递。
		if mailfolders.IsStandardTarget(box.LocalFolder) && (i != 0 || box.LocalFolder != importpath.Role(part)) {
			return "", nil
		}
		if i == len(parts)-1 {
			if box.NoSelect || (folder.bound != "" && name != folder.bound) ||
				(mailfolders.IsStandardTarget(folder.id) && box.LocalFolder != folder.id) {
				return "", nil
			}
			return name, nil
		}
		if i < len(parts)-1 && (box.Delimiter != c.delimiter || slices.Contains(box.Attrs, imap.MailboxAttrNoInferiors)) {
			return "", nil
		}
	}
	if folder.bound != "" && name != folder.bound {
		return "", nil
	}
	return name, missing
}
