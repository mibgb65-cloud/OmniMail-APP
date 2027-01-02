package foxindex

import (
	"context"
	"encoding/binary"
	"strings"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/clients"
)

type folderKey struct {
	uid     uint32
	message string
}

type folderLocation struct {
	path     string
	validity uint32
}

// FolderHints 只在同一来源邮箱、同一目标账户的导入任务中共享，不持久化客户端内部编号。
type FolderHints struct {
	locations map[folderKey]folderLocation
	bytes     int
}

func (h *FolderHints) Remember(uid, validity uint32, message, path string) {
	if h == nil || h.bytes < 0 || uid == 0 || message == "" || path == "" || len(message) > 900 || len(path) > 4096 {
		return
	}
	if h.locations == nil {
		h.locations = make(map[folderKey]folderLocation)
	}
	key := folderKey{uid, strings.ToLower(message)}
	if old, ok := h.locations[key]; ok {
		if old.path != path || old.validity != 0 && validity != 0 && old.validity != validity {
			h.locations[key] = folderLocation{}
			return
		}
		if validity == 0 {
			validity = old.validity
		}
	} else {
		// 达到上限时停用本次推断，避免遗漏后续的冲突记录。
		h.bytes += len(message) + len(path) + 64
		if h.bytes > 96<<20 {
			h.locations, h.bytes = nil, -1
			return
		}
	}
	h.locations[key] = folderLocation{path, validity}
}

type matchedBox struct {
	path     string
	ids      map[string]bool
	conflict bool
}

type mailLocation struct{ box, uid, validity uint32 }

// 只有本机文件夹与同步记录一致，才可用旧 UID 定位。POP 邮件仍能按原始邮件编号查找。
func (s *Store) loadLocations(ctx context.Context, src *clients.FoxIndex) {
	local, err := numbers(ctx, src.Files["Boxes/mId_bId.map"])
	if err != nil {
		return
	}
	remote, err := numbers(ctx, src.Files["sync/1/mid_bid.map"])
	if err != nil {
		return
	}
	uids, err := numbers(ctx, src.Files["sync/1/imapuid.map"])
	if err != nil {
		return
	}
	validity := boxValidity(ctx, src)
	s.locations = make(map[uint32]mailLocation)
	for id, box := range local {
		_, indexed := s.messageIDs[id]
		if indexed && box != 0 && remote[id] == box && uids[id] != 0 && src.Active[id] && (s.boxes.all == nil || s.boxes.all[id]) {
			s.locations[id] = mailLocation{box, uids[id], validity[box]}
		}
	}
}

// 7.2 的文件夹编号由各账户自行分配。至少三封不同邮件的 Message-ID 和 UID
// 均匹配同一目录才复用名称。客户端有 UIDVALIDITY 时还要核对目录版本。
func (s *Store) MatchFolders(ctx context.Context, src *clients.FoxIndex, hints *FolderHints) {
	s.loadLocations(ctx, src)
	s.ApplyFolderHints(ctx, hints)
}

// ApplyFolderHints 复用本次新核实的目录名，返回仍需从系统分类移入自定义目录的本机编号。
func (s *Store) ApplyFolderHints(ctx context.Context, hints *FolderHints) []uint32 {
	if hints == nil || len(hints.locations) < 3 {
		return nil
	}
	matches := map[uint32]*matchedBox{}
	for id, loc := range s.locations {
		if ctx.Err() != nil {
			return nil
		}
		mid := strings.ToLower(s.messageID(s.messageIDs[id]))
		location, ok := hints.locations[folderKey{loc.uid, mid}]
		if !ok {
			continue
		}
		match := matches[loc.box]
		if match == nil {
			match = &matchedBox{path: location.path, ids: map[string]bool{}}
			matches[loc.box] = match
		}
		if location.path == "" || location.path != match.path || location.validity != 0 && loc.validity != location.validity {
			match.conflict = true
		}
		if len(match.ids) < 3 {
			match.ids[mid] = true
		}
	}
	paths := map[uint32]string{}
	for id, loc := range s.locations {
		if ctx.Err() != nil {
			return nil
		}
		m := matches[loc.box]
		if m == nil || m.conflict || len(m.ids) < 3 || importpath.Role(m.path) != "" {
			continue
		}
		ref := s.messageIDs[id]
		if other, seen := paths[ref]; seen && other != m.path {
			paths[ref] = ""
		} else {
			paths[ref] = m.path
		}
	}
	var changed []uint32
	for id := range s.locations {
		ref := s.messageIDs[id]
		if paths[ref] != "" && importpath.Role(s.boxes.preferred[ref]) != "" {
			changed = append(changed, id)
		}
	}
	for ref, path := range paths {
		if path != "" {
			s.boxes.preferred[ref] = path
		}
	}
	return changed
}

func boxValidity(ctx context.Context, src *clients.FoxIndex) map[uint32]uint32 {
	var table textTable
	defer func() {
		if table.file != nil {
			table.file.Close()
		}
	}()
	if table.open(ctx, src, "sync/1/box_sync") != nil {
		return nil
	}
	values := map[uint32]uint32{}
	for id := range table.spans {
		if ctx.Err() != nil {
			return nil
		}
		record, err := table.bytes(id, 106)
		if err == nil && len(record) == 106 && string(record[87:98]) == "UIDValidity" {
			values[id] = binary.LittleEndian.Uint32(record[102:])
		}
	}
	return values
}
