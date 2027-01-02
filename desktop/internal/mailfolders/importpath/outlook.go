package importpath

import "strings"

// 部分 OST 在 IPM_SUBTREE 外多一层本地化的存储根目录。只展开存储开头的结构，
// 自定义目录下同名的子文件夹仍属于用户自己的目录树。
func outlookPath(path string) string {
	if strings.HasPrefix(path, "Outlook - ") {
		_, path, _ = strings.Cut(path, "/")
	}
	root, next, _ := strings.Cut(path, "/")
	if outlookRoot(root) {
		branch, rest, _ := strings.Cut(next, "/")
		if strings.EqualFold(branch, "IPM_SUBTREE") {
			return rest
		}
	}
	if strings.EqualFold(root, "IPM_SUBTREE") {
		return next
	}
	return path
}

func outlookRoot(name string) bool {
	for _, prefix := range []string{"root - ", "root folder - ", "根目录 - ", "根目錄 - ", "根文件夹 - ", "根 - "} {
		if strings.HasPrefix(strings.ToLower(name), prefix) {
			return true
		}
	}
	return false
}

func withoutComputerSuffix(name string) (string, bool) {
	for _, suffix := range []string{"(this computer only)", "(仅限于此计算机)", "(仅限此计算机)", "(仅此计算机)", "（仅限于此计算机）", "（仅限此计算机）", "（仅此计算机）"} {
		if start := len(name) - len(suffix); start >= 0 && strings.EqualFold(name[start:], suffix) {
			return strings.TrimSpace(name[:start]), true
		}
	}
	return name, false
}

func Outlook(path string) string {
	path = outlookPath(path)
	name, rest, nested := strings.Cut(path, "/")
	if base, local := withoutComputerSuffix(name); local && Role(base) != "" {
		path = base
		if nested {
			path += "/" + rest
		}
	}
	return Clean(path)
}

// 仅识别 Outlook 标为“仅限此计算机”的同步日志，不影响用户创建的同名目录。
func OutlookSyncLog(path string) bool {
	first, _, _ := strings.Cut(outlookPath(path), "/")
	name, local := withoutComputerSuffix(first)
	return local && (name == "同步问题" || strings.EqualFold(name, "sync issues"))
}

// 仅过滤非邮件目录的空标记。目录里若有可读取的邮件，仍按路径导入。
func OutlookContainer(path string) bool {
	if path == "" {
		return true
	}
	first, child, nested := strings.Cut(strings.ToLower(path), "/")
	if first == "inbox" && nested && Role(child) != "" {
		return true
	}
	if outlookRoot(first) {
		return true
	}
	first, local := withoutComputerSuffix(first)
	if local && !nested && Role(first) == "" {
		return true
	}
	switch first {
	case "ipm_subtree", "non_ipm_subtree", "top of personal folders", "top of outlook data file", "个人文件夹顶层", "outlook 数据文件顶层",
		"recoverable items", "conversation action settings", "quick step settings", "sync issues", "rss feeds", "notes", "note", "tasks", "contacts", "calendar", "journal", "attività", "contatti", "calendario",
		"同步问题", "rss 源", "rss 订阅", "日历", "便笺", "联系人", "任务", "日记", "快速步骤设置", "会话操作设置":
		return true
	}
	return false
}
