package clients

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 同一账户的搜索索引共享一份预览快照，索引中的数据不能指定文件路径。
type FoxIndex struct {
	Files  map[string]File
	Active map[uint32]bool
}

func foxIndex(account string) *FoxIndex {
	root := filepath.Join(account, "Indexes")
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		return nil
	}
	index := &FoxIndex{Files: make(map[string]File), Active: map[uint32]bool{}}
	paths := []string{
		"senddate.ind", "recvdate.ind", "recipients/from.ind", "recipients/tos.ind",
		"recipients/ccs.ind", "recipients/bccs.ind", "msgid/id_msgid.map", "msgid/inReply.map", "attach/attach.idx",
	}
	for _, table := range []string{"msgBody/bodytxt_txt", "subject/subject_txt", "msgExt/exttxt_txt", "msgid/msgid_id_org", "email/emailid_org"} {
		paths = append(paths, table+".map", table+".rec0")
	}
	paths = append(paths, "Boxes/all.box", "Boxes/unread.box", "Boxes/sent.box", "Boxes/draft.box", "Boxes/spam.box", "Mime/Decode.map", "Mime/Decode.rec0")
	paths = append(paths, "Boxes/mId_bId.map", "sync/1/mid_bid.map", "sync/1/imapuid.map", "sync/1/box_sync.map", "sync/1/box_sync.rec0")
	for _, name := range paths {
		dir := root
		if strings.HasPrefix(name, "Boxes/") || strings.HasPrefix(name, "Mime/") || strings.HasPrefix(name, "sync/") {
			dir = account
		}
		path := filepath.Join(dir, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() < 32 {
			continue
		}
		index.Files[name] = File{Path: path, Root: account, SizeBytes: info.Size(), ModTime: info.ModTime()}
	}
	hasBody := index.Files["msgBody/bodytxt_txt.map"].Path != "" && index.Files["msgBody/bodytxt_txt.rec0"].Path != ""
	hasSync := index.Files["sync/1/imapuid.map"].Path != "" && index.Files["sync/1/box_sync.map"].Path != ""
	if !hasBody && !hasSync && index.Files["Boxes/all.box"].Path == "" {
		return nil
	}
	return index
}

// 只关联 Mails 中目录分片、编号和索引完全对应的邮件，避免复用残留的已删除记录。
func foxIndexID(account, path string) uint32 {
	rel, err := filepath.Rel(account, path)
	if err != nil {
		return 0
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 4 || !strings.EqualFold(parts[0], "Mails") {
		return 0
	}
	id, err := strconv.ParseUint(parts[3], 10, 32)
	if err != nil || id == 0 || parts[3] != strconv.FormatUint(id, 10) || parts[1] != strconv.FormatUint(id%32, 10) || parts[2] != strconv.FormatUint(id/32%32, 10) {
		return 0
	}
	return uint32(id)
}
