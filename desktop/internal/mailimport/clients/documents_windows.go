package clients

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func platformRoots() []Root {
	var roots []Root
	if path, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil && isFixedPath(path) {
		roots = append(roots, documentRoots(path)...)
	}
	// 自定义安装的 Foxmail 将 Storage 放在程序旁。只读取安装路径，不执行注册命令。
	for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, view := range []uint32{registry.WOW64_64KEY, registry.WOW64_32KEY} {
			for _, key := range []string{`Software\Microsoft\Windows\CurrentVersion\App Paths\Foxmail.exe`, `Software\Clients\Mail\Foxmail\shell\open\command`} {
				if dir := foxInstallDir(hive, key, view); dir != "" {
					roots = append(roots, Root{filepath.Join(dir, "Storage"), foxmail}, Root{filepath.Join(dir, "Mail"), foxmail}, Root{filepath.Join(dir, "Data"), foxmail}, Root{filepath.Join(dir, "Archive"), foxmail})
				}
			}
		}
	}
	roots = append(roots, outlookRoots()...)
	drives, _ := windows.GetLogicalDrives()
	for letter := 'A'; letter <= 'Z'; letter++ {
		if drives&(1<<(letter-'A')) == 0 {
			continue
		}
		drive := string(letter) + `:\`
		if !isFixedPath(drive) {
			continue
		}
		for _, name := range []string{"Foxmail 7.2", "Foxmail", "Program Files/Foxmail 7.2", "Program Files (x86)/Foxmail 7.2"} {
			roots = append(roots, Root{filepath.Join(drive, filepath.FromSlash(name), "Storage"), foxmail})
		}
		roots = append(roots, Root{filepath.Join(drive, "MailMasterData"), mailMaster})
	}
	return roots
}

// 经典 Outlook 可在用户设置或策略中指定本机 PST/OST 目录，仅使用这两个数据目录项。
func outlookRoots() []Root {
	var roots []Root
	for _, base := range []string{"Software\\Microsoft\\Office", "Software\\Policies\\Microsoft\\Office"} {
		for _, version := range []string{"16.0", "15.0", "14.0"} {
			key, err := registry.OpenKey(registry.CURRENT_USER, base+"\\"+version+"\\Outlook", registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			for _, name := range []string{"ForcePSTPath", "ForceOSTPath"} {
				path, kind, err := key.GetStringValue(name)
				if err == nil && kind == registry.EXPAND_SZ {
					path, err = registry.ExpandString(path)
				}
				path = filepath.Clean(strings.TrimSpace(path))
				if err == nil && isFixedPath(path) && filepath.Dir(path) != path {
					roots = append(roots, Root{path, outlook})
				}
			}
			key.Close()
		}
	}
	return roots
}

func isFixedPath(path string) bool {
	vol := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || len(vol) != 2 || vol[1] != ':' {
		return false
	}
	ptr, err := windows.UTF16PtrFromString(vol + `\`)
	return err == nil && windows.GetDriveType(ptr) == windows.DRIVE_FIXED
}

func foxInstallDir(hive registry.Key, key string, view uint32) string {
	k, err := registry.OpenKey(hive, key, registry.QUERY_VALUE|view)
	if err != nil {
		return ""
	}
	defer k.Close()
	val, _, err := k.GetStringValue("")
	if err != nil {
		return ""
	}
	val = strings.TrimSpace(val)
	if strings.HasPrefix(val, "\"") {
		val, _, _ = strings.Cut(val[1:], "\"")
	}
	if !strings.EqualFold(filepath.Base(val), "Foxmail.exe") || !isFixedPath(val) {
		return ""
	}
	return filepath.Dir(val)
}
