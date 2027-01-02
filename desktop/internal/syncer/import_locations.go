package syncer

import (
	"context"
	"strings"

	"omnimail/internal/mailfolders/importpath"
)

type importGroups struct {
	names []string
	rows  map[string][]int
}

func newImportGroups() importGroups { return importGroups{rows: make(map[string][]int)} }

func (g *importGroups) add(name string, i int) {
	if len(g.rows[name]) == 0 {
		g.names = append(g.names, name)
	}
	g.rows[name] = append(g.rows[name], i)
}

type lookupMode uint8

const (
	originalFolder lookupMode = iota
	verifiedLocation
	byMessageID
)

func (r *ImportReader) checkOtherFolders(ref ImportLookup, validity uint32) bool {
	return ref.Validity != 0 && ref.UID != 0 && (ref.Validity != validity || len(r.catalog.names) > 1)
}

// 先核对原目录中的 UID，再核对旧版本对应的其他目录。只有原目录允许按邮件编号搜索。
func (r *ImportReader) readGroup(ctx context.Context, refs []ImportLookup, indices []int, paths []string, versions map[string]uint32, visit func(int, *ImportOriginal)) bool {
	primary, exact, fallback := newImportGroups(), newImportGroups(), newImportGroups()
	var unresolved []int
	for _, i := range indices {
		if paths[i] != "" {
			primary.add(paths[i], i)
		} else if refs[i].Validity != 0 && refs[i].UID != 0 {
			unresolved = append(unresolved, i)
		} else {
			visit(i, nil)
		}
	}
	for _, name := range primary.names {
		ok := r.readFolder(ctx, name, refs, primary.rows[name], originalFolder, func(i int, original *ImportOriginal, validity uint32) {
			versions[name] = validity
			if original == nil && r.checkOtherFolders(refs[i], validity) {
				unresolved = append(unresolved, i)
				return
			}
			visit(i, original)
		})
		if !ok {
			return false
		}
	}
	if len(unresolved) == 0 {
		return true
	}
	finish := func(i int, original *ImportOriginal, _ uint32) {
		if original == nil && paths[i] != "" && !refs[i].FormatOnly {
			fallback.add(paths[i], i)
		} else {
			visit(i, original)
		}
	}
	choices, ok := r.locateByVersion(ctx, refs, unresolved, versions)
	if !ok {
		return false
	}
	for _, i := range unresolved {
		if ctx.Err() != nil || r.cli == nil {
			return false
		}
		if name := choices[i]; name != "" && name != paths[i] {
			exact.add(name, i)
		} else {
			finish(i, nil, 0)
		}
	}
	for _, name := range exact.names {
		if !r.readFolder(ctx, name, refs, exact.rows[name], verifiedLocation, finish) {
			return false
		}
	}
	for _, name := range fallback.names {
		if !r.readFolder(ctx, name, refs, fallback.rows[name], byMessageID, func(i int, m *ImportOriginal, _ uint32) { visit(i, m) }) {
			return false
		}
	}
	return true
}

func (o *ImportOriginal) FolderPath() string {
	if name := importpath.Name(o.box.LocalFolder); name != "" {
		return name
	}
	path := o.box.RemoteName
	if o.box.Delimiter != "" {
		path = strings.ReplaceAll(path, o.box.Delimiter, "/")
	}
	path = importpath.Clean(path)
	if importpath.Role(path) != "" {
		return ""
	}
	return path
}
