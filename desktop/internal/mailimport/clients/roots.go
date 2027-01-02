package clients

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	thunderbird = "Thunderbird"
	outlook     = "Outlook"
	apple       = "Apple Mail"
	foxmail     = "Foxmail"
	live        = "Windows Live Mail"
	maildir     = "Maildir"
	evolution   = "Evolution"
	mailMaster  = "NetEase MailMaster"
	flashMail   = "NetEase Flash Mail"
)

type Root struct {
	Path   string
	Client string
}

func DefaultRoots() []Root {
	home, _ := os.UserHomeDir()
	roots := defaultRoots(runtime.GOOS, home, os.Getenv)
	roots = append(roots, platformRoots()...)
	roots = append(roots, profileRoots(roots)...)
	return append(roots, foxmailRoots(roots)...)
}

func documentRoots(path string) []Root {
	return []Root{
		{filepath.Join(path, "Outlook Files"), outlook},
		{filepath.Join(path, "Outlook 文件"), outlook},
		{filepath.Join(path, "Foxmail"), foxmail},
		{filepath.Join(path, "Foxmail Files"), foxmail},
		{filepath.Join(path, "MailMasterData"), mailMaster},
	}
}

// 仅探测客户端专用位置，额外位置可由客户端配置或系统选择器提供。
func defaultRoots(platform, home string, env func(string) string) []Root {
	var roots []Root
	add := func(base, client string, dirs ...string) {
		if !filepath.IsAbs(base) {
			return
		}
		for _, dir := range dirs {
			roots = append(roots, Root{Path: filepath.Join(base, filepath.FromSlash(dir)), Client: client})
		}
	}
	switch platform {
	case "windows":
		add(env("APPDATA"), thunderbird, "Thunderbird/Profiles", "Thunderbird ESR/Profiles")
		add(env("LOCALAPPDATA"), outlook, "Microsoft/Outlook")
		add(env("LOCALAPPDATA"), live, "Microsoft/Windows Live Mail")
		for _, base := range []string{home, env("OneDrive"), env("OneDriveCommercial")} {
			if filepath.IsAbs(base) {
				roots = append(roots, documentRoots(filepath.Join(base, "Documents"))...)
			}
		}
		add(env("APPDATA"), mailMaster, "NetEase/MailMaster", "NetEase/MailMasterData")
		add(env("LOCALAPPDATA"), mailMaster, "NetEase/MailMaster", "NetEase/MailMasterData")
		for _, base := range []string{env("ProgramFiles"), env("ProgramFiles(x86)")} {
			add(base, flashMail, "NetEase/网易闪电邮/account")
		}
		for _, base := range []string{env("APPDATA"), env("LOCALAPPDATA"), env("ProgramFiles"), env("ProgramFiles(x86)"), filepath.VolumeName(home) + string(filepath.Separator)} {
			add(base, foxmail, "Foxmail 7.2/Storage", "Foxmail 7.1/Storage", "Foxmail/Storage", "Foxmail/Data", "Foxmail 7.0/Data", "Foxmail/Foxmail 7.2/Storage", "Tencent/Foxmail/Storage", "Foxmail/Mail", "Foxmail 7.2/Archive")
		}
	case "darwin":
		add(home, apple, "Library/Mail")
		add(home, mailMaster, "Library/Containers/com.netease.macmail/Data/Library/Application Support/data", "Library/Application Support/NetEase/MailMaster")
		add(home, thunderbird, "Library/Thunderbird/Profiles")
		add(home, foxmail, "Library/Containers/com.tencent.Foxmail/Data/Library/Application Support/Foxmail")
		add(home, outlook, "Documents/Outlook Files")
	default:
		add(home, thunderbird, ".thunderbird", ".mozilla-thunderbird", "snap/thunderbird/common/.thunderbird", ".var/app/org.mozilla.Thunderbird/.thunderbird")
		add(home, mailMaster, ".config/MailMaster/data", ".local/share/MailMaster/data")
		add(home, evolution, ".local/share/evolution/mail/local", ".var/app/org.gnome.Evolution/data/evolution/mail/local")
	}
	if platform != "windows" {
		add(home, maildir, "Maildir")
	}
	return roots
}

func pathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

func namedClient(name string) string {
	switch strings.ToLower(name) {
	case "thunderbird", ".thunderbird", ".mozilla-thunderbird", "imapmail":
		return thunderbird
	case "foxmail", "foxmail 7.2", "foxmail 7.1", "foxmail files":
		return foxmail
	case "mailmasterdata", "mailmaster", "网易邮箱大师":
		return mailMaster
	case "网易闪电邮":
		return flashMail
	case "windows live mail":
		return live
	case "apple mail":
		return apple
	case "maildir":
		return maildir
	case "outlook files", "outlook 文件":
		return outlook
	case "evolution":
		return evolution
	}
	return ""
}
