package clients

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func (s *scanner) classify(path string, dir *folder) (Kind, string) {
	name := strings.ToLower(filepath.Base(path))
	if dir.outlookOnly && !strings.HasSuffix(name, ".pst") && !strings.HasSuffix(name, ".ost") {
		return "", ""
	}
	parent := filepath.Base(filepath.Dir(path))
	switch {
	case dir.foxStore && isFoxCache(dir.account, path):
		return FoxCache, "MIME"
	case strings.HasSuffix(name, ".ost"):
		dir.client = outlook
		return OST, "OST"
	case strings.HasSuffix(name, ".emlx"):
		dir.client = apple
		return EMLX, "EMLX"
	case strings.HasSuffix(name, ".fox"):
		if !isFoxArchive(path) {
			s.notice("foxmail")
			return "", ""
		}
		dir.client = foxmail
		return FOX, "FOX"
	// Foxmail 7 的 Boxes 里是文件夹索引，旧邮件库才有同名 IND 文件。
	case dir.foxStore && strings.EqualFold(parent, "Boxes") && strings.HasSuffix(name, ".box") && !hasFoxmailIndex(path):
		return "", ""
	case strings.HasSuffix(name, ".box") && (dir.client == foxmail || dir.single || hasFoxmailIndex(path)):
		dir.client = foxmail
		return BOX, "BOX"
	case dir.client == foxmail && (strings.HasSuffix(name, ".box6") || strings.HasSuffix(name, ".mail")):
		s.notice("foxmail")
		return "", ""
	}
	if (parent == "cur" || parent == "new") && (dir.maildir || dir.client == thunderbird || dir.client == maildir || dir.client == evolution) && !strings.HasSuffix(name, ".msf") {
		return EML, "Maildir"
	}
	if kind, ok := ByExtension(path); ok {
		if kind == PST {
			dir.client = outlook
		}
		return kind, strings.ToUpper(string(kind))
	}
	if dir.client == foxmail || dir.client == outlook || dir.client == live || dir.client == mailMaster || dir.client == flashMail {
		return "", ""
	}
	// Thunderbird 的 mbox 通常没有扩展名，目录旁的 .msf 只是索引。
	if name == "mbox" && strings.HasSuffix(strings.ToLower(parent), ".mbox") {
		dir.client = apple
		return MBOX, "MBOX"
	}
	if strings.HasSuffix(name, ".msf") || strings.HasSuffix(name, ".sqlite") || strings.HasSuffix(name, ".dat") {
		return "", ""
	}
	isBox := dir.client == thunderbird && dir.account != "" || strings.HasSuffix(parent, ".sbd") || hasIndex(path)
	if isBox || name == "inbox" || name == "sent" || name == "archive" {
		if startsWithFrom(path) {
			if dir.client == "" && isBox {
				dir.client = thunderbird
			}
			return MBOX, "MBOX"
		}
	}
	return "", ""
}

func hasIndex(path string) bool {
	if filepath.Ext(path) != "" {
		return false
	}
	info, err := os.Lstat(path + ".msf")
	return err == nil && info.Mode().IsRegular()
}

func startsWithFrom(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	line, _ := bufio.NewReader(io.LimitReader(f, 1024)).ReadBytes('\n')
	return bytes.HasPrefix(line, []byte("From ")) && bytes.Contains(line, []byte(":"))
}
