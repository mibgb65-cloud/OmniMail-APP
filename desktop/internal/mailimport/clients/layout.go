package clients

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"

	"omnimail/internal/contactval"
)

type folder struct {
	client      string
	outlookOnly bool
	account     string
	email       string
	single      bool
	maildir     bool
	foxStore    bool
	foxIndex    *FoxIndex
	foxKey      *File
	profile     bool
	servers     map[string]string
}

var mailMasterSuffix = regexp.MustCompile("_[0-9]+$")
var copySuffix = regexp.MustCompile(`\s*\([0-9]+\)$`)
var appleVersion = regexp.MustCompile(`^V[0-9]+$`)

func addressFromName(name string) string {
	if !strings.Contains(name, "@") {
		return ""
	}
	name = copySuffix.ReplaceAllString(name, "")
	email, _ := contactval.NormalizeEmail(name)
	return email
}

func (d *folder) identify(path string, entries []fs.DirEntry) {
	name := filepath.Base(path)
	parent := filepath.Base(filepath.Dir(path))
	d.profile = false
	if d.client == "" {
		d.client = namedClient(name)
		if d.client == "" {
			d.client = namedClient(parent)
		}
	}
	accountName := name
	if d.client == mailMaster {
		accountName = mailMasterSuffix.ReplaceAllString(name, "")
	}
	// 支持单独选中账户目录。客户端账户内的子文件夹名不能覆盖账户身份。
	if email := addressFromName(accountName); email != "" && (d.account == "" || d.client == "") {
		d.account, d.email = path, email
	}
	if d.servers != nil && (strings.EqualFold(parent, "Mail") || strings.EqualFold(parent, "ImapMail")) {
		d.account = path
		d.email = addressFromName(name)
		if email, exists := d.servers[pathKey(path)]; exists {
			d.email = email
		}
		d.servers = nil
	}
	if (strings.EqualFold(parent, "ImapMail") || d.client == thunderbird && strings.EqualFold(parent, "Mail")) && d.account == "" {
		d.account, d.email = path, addressFromName(name)
	}
	if d.client == live && strings.EqualFold(parent, live) || d.client == foxmail && d.account == "" && (strings.EqualFold(parent, "Storage") || strings.EqualFold(parent, "Data") || strings.EqualFold(parent, "Mail")) {
		d.account, d.email = path, addressFromName(name)
	}
	if appleVersion.MatchString(parent) && (d.client == apple || strings.EqualFold(filepath.Base(filepath.Dir(filepath.Dir(path))), "Mail")) {
		d.client, d.account, d.email = apple, path, addressFromName(name)
		if email, ok := d.servers[strings.ToLower(name)]; ok {
			d.email = email
		}
		d.servers = nil
	}
	if strings.HasSuffix(strings.ToLower(name), ".mbox") && d.client == "" {
		d.client = apple
		if d.account == "" {
			d.account = path
		}
	}
	var hasCur, hasNew, hasMail, prefs bool
	var mails, boxes, accountFile, mailDB, mimeDir bool
	var liveConfig string
	for _, e := range entries {
		if e.Type()&fs.ModeSymlink != 0 {
			continue
		}
		switch e.Name() {
		case "cur":
			hasCur = e.IsDir()
		case "new":
			hasNew = e.IsDir()
		case "Mail", "ImapMail":
			hasMail = hasMail || e.IsDir()
		case "prefs.js":
			prefs = e.Type().IsRegular()
		}
		switch strings.ToLower(e.Name()) {
		case "mime":
			mimeDir = e.IsDir()
		case "mails":
			mails = e.IsDir()
		case "boxes":
			boxes = true
		case "mail.db":
			mailDB = true
		case "account.rec0":
			accountFile = true
		}
		if e.Type().IsRegular() && strings.EqualFold(filepath.Ext(e.Name()), ".oeaccount") {
			if liveConfig == "" {
				liveConfig = e.Name()
			} else {
				liveConfig = "-"
			}
		}
	}
	if mailDB && mailMasterSuffix.MatchString(name) {
		if email := addressFromName(mailMasterSuffix.ReplaceAllString(name, "")); email != "" {
			d.client, d.account, d.email = mailMaster, path, email
		}
	}
	if (mails || mimeDir) && (boxes || accountFile || d.client == foxmail || strings.EqualFold(parent, "Storage")) {
		d.client, d.account, d.foxStore = foxmail, path, true
		d.foxIndex = foxIndex(path)
		d.foxKey = foxKey(path)
		d.email = addressFromName(name)
	}
	if liveConfig != "" {
		d.client, d.account, d.email = live, path, ""
		if liveConfig != "-" {
			d.email = liveAddress(path, liveConfig)
		}
	}
	if hasMail && (prefs || d.client == thunderbird && d.account == "") {
		d.client, d.profile = thunderbird, true
		d.servers = make(map[string]string)
		if prefs {
			d.servers = thunderbirdAddresses(path)
		}
	}
	if hasCur && (hasNew || d.client == thunderbird || d.client == maildir || d.client == evolution) {
		if d.client == "" {
			d.client = maildir
		}
		if d.account == "" {
			d.account = path
		}
		d.maildir = true
	}
}

func (d folder) ignore(name string) bool {
	if d.client == mailMaster && (attachmentDir(name) || strings.EqualFold(name, "parts") || strings.EqualFold(name, "cache") || strings.EqualFold(name, "Application")) {
		return true
	}
	if d.foxStore && strings.EqualFold(name, "Indexes") {
		return true
	}
	if d.client == foxmail && (attachmentDir(name) || strings.EqualFold(name, "Temp")) {
		return true
	}
	if strings.HasPrefix(name, ".") && !d.maildir && d.client != evolution && d.client != maildir {
		return true
	}
	if name == "__MACOSX" || name == "tmp" && d.maildir {
		return true
	}
	if d.client == apple && (name == "Attachments" || name == "MailData" || name == "Mail Downloads") {
		return true
	}
	return d.profile && name != "Mail" && name != "ImapMail"
}
