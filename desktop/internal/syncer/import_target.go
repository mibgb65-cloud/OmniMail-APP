package syncer

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
)

type ImportSyncFolder struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	Role       string `json:"role"`
	Delimiter  string `json:"delimiter"`
	Selectable bool   `json:"selectable"`
	CanCreate  bool   `json:"canCreate"`
}

// 新建时 FolderID 是父级（空值表示邮箱顶层），其余情况必须指定已有目录。
type ImportSyncTarget struct {
	Create   bool   `json:"create"`
	FolderID string `json:"folderId"`
	Name     string `json:"name"`
}

func importTargetFolder(account string, box mailproto.DiscoveredMailbox) ImportSyncFolder {
	key := fmt.Sprintf("%q %q %q", box.RemoteName, box.Delimiter, box.LocalFolder)
	return ImportSyncFolder{
		ID:         mailfolders.ID(account, key),
		Path:       box.RemoteName,
		Role:       box.LocalFolder,
		Delimiter:  box.Delimiter,
		Selectable: !box.NoSelect,
		CanCreate:  box.Delimiter != "" && !slices.Contains(box.Attrs, imap.MailboxAttrNoInferiors) && !slices.Contains(box.Attrs, imap.MailboxAttrNonExistent),
	}
}

func (p *ImportSyncPlan) setTargets(folders []*pstFolder, boxes []mailproto.DiscoveredMailbox) {
	p.Targets = []ImportSyncFolder{}
	preferred := p.preferredTarget(folders, boxes)
	for _, box := range boxes {
		if box.LocalFolder == "inbox" {
			p.Delimiter = box.Delimiter
		}
		if box.RemoteName == "" || strings.IndexFunc(box.RemoteName, unicode.IsControl) >= 0 || (box.LocalFolder != "custom" && !mailfolders.IsStandardTarget(box.LocalFolder)) {
			continue
		}
		target := importTargetFolder(p.AccountID, box)
		p.Targets = append(p.Targets, target)
		if target.Selectable && target.Path == preferred {
			p.SuggestedID = target.ID
		}
	}
	slices.SortFunc(p.Targets, func(a, b ImportSyncFolder) int { return strings.Compare(a.Path, b.Path) })
}

func (p *ImportSyncPlan) preferredTarget(folders []*pstFolder, boxes []mailproto.DiscoveredMailbox) string {
	if len(folders) != 1 {
		return ""
	}
	f := folders[0]
	if p.folder == f.id {
		p.SuggestedName = path.Base(f.path)
	}
	var pending string
	for _, m := range f.messages {
		if m.pending == "" {
			continue
		}
		if pending != "" && pending != m.pending {
			return ""
		}
		pending = m.pending
	}
	if pending != "" {
		return strings.TrimPrefix(pending, p.AccountID+":")
	}
	if p.folder != f.id {
		return ""
	}
	if f.remote != "" && len(f.missing) == 0 {
		return f.remote
	}
	// 早期 Outlook 导入可能保留存储根目录。只推荐去掉该前缀后路径完全相符的目录。
	clean := importpath.Outlook(f.path)
	if clean == "" || clean == f.path {
		return ""
	}
	remote, missing := newImportCatalog(boxes).match(&pstFolder{path: clean})
	if len(missing) > 0 {
		return ""
	}
	return remote
}

func (p ImportSyncPlan) resolve(target ImportSyncTarget, boxes []mailproto.DiscoveredMailbox) (string, string, error) {
	var base string
	delim := p.Delimiter
	if target.FolderID != "" {
		i := slices.IndexFunc(p.Targets, func(f ImportSyncFolder) bool { return f.ID == target.FolderID })
		if i < 0 {
			return "", "", errImportChanged
		}
		f := p.Targets[i]
		delim = f.Delimiter
		if !target.Create && f.Selectable && target.Name == "" {
			return f.Path, delim, nil
		}
		if !f.CanCreate {
			return "", "", errImportChanged
		}
		base = f.Path + delim
	}
	if !target.Create {
		return "", "", errImportChanged
	}
	name, err := mailfolders.ImportCreatePath(boxes, p.AccountID, target.FolderID, base, delim, target.Name)
	return name, delim, err
}

func (p *ImportSyncPlan) Choose(target ImportSyncTarget) (string, error) {
	if len(target.Name) > 1024 || len(target.FolderID) > 128 {
		return "", errImportChanged
	}
	target.Name = strings.TrimSpace(target.Name)
	name, delim, err := p.resolve(target, nil)
	if err != nil {
		return "", err
	}
	p.destination = &target
	if delim != "" {
		name = strings.ReplaceAll(name, delim, " / ")
	}
	return name, nil
}
