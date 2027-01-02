package importpath

import (
	"strings"
	"testing"
)

func TestImportPathRetainsOnlyMailHierarchy(t *testing.T) {
	for raw, want := range map[string]string{
		"Outlook - archive/Root - Mailbox/IPM_SUBTREE/已发送邮件":              "Sent",
		"Outlook - archive/Root - Mailbox/IPM_SUBTREE":                    "",
		"Outlook - store/根目录 - 邮箱/IPM_SUBTREE/收件箱":                        "INBOX",
		"Outlook - store/根目录 - 邮箱/IPM_SUBTREE/已发送":                        "Sent",
		"Outlook - store/根目录 - 邮箱/IPM_SUBTREE/已归档":                        "Archive",
		"Outlook - store/根目录 - 邮箱/IPM_SUBTREE/客户/产品":                      "客户/产品",
		"Outlook - store/根目录 - 邮箱/IPM_SUBTREE/草稿 (仅限于此计算机)":               "Drafts",
		"Outlook - store/IPM_SUBTREE/Drafts (This computer only)/Clients": "Drafts/Clients",
		"Outlook - store/客户/IPM_SUBTREE/已发送":                              "客户/IPM_SUBTREE/已发送",
		"Outlook - backup/Top of Personal Folders/Inbox/重要":               "INBOX/重要",
		"Outlook - backup/已删除邮件":                                          "Trash",
		"Outlook - original":                                              "",
		"[Gmail]/Sent Mail":                                               "Sent",
		"[Google Mail]/All Mail":                                          "Archive",
		"Local Folders/Unsent Messages":                                   "Drafts",
		"POP3/客户/合同":                                                      "客户/合同",
		"Local Folders/项目/发件箱":                                            "项目/发件箱",
		"INBOX/Sent Messages":                                             "Sent",
		"INBOX/已发送/往来":                                                    "Sent/往来",
		"POP3/收件箱":                                                        "INBOX",
		"本地文件夹/Junk E-mail":                                               "Junk",
		"客户/草稿":                                                           "客户/草稿",
		"客户/Inbox/Sent":                                                   "客户/Inbox/Sent",
		"项目\\合同/2026":                                                     "项目/合同/2026",
		"客户/.././有\r\n效/10%*":                                             "客户/有效/10％＊",
	} {
		if got := Outlook(raw); got != want {
			t.Errorf("%q => %q, want %q", raw, got, want)
		}
	}
	if !OutlookContainer("Contacts/Business") || OutlookContainer("客户/Contacts") {
		t.Fatal("只应跳过非邮件目录的空标记")
	}
	name := strings.Repeat("长", 120)
	if a, b := Segment(name+"A"), Segment(name+"B"); a == b || len([]rune(a)) > 100 {
		t.Fatal("截短后文件夹名称发生冲突")
	}
}

func TestOutlookSystemFolders(t *testing.T) {
	for _, name := range []string{"根目录 - 公用文件夹", "根目录 - 邮箱/视图", "联系人 (仅限于此计算机)", "日历 (仅限于此计算机)", "同步问题 (仅限于此计算机)/本地故障"} {
		if !OutlookContainer(Outlook("Outlook - archive/" + name)) {
			t.Errorf("保留了非邮件目录 %q", name)
		}
	}
	if !OutlookSyncLog("Outlook - archive/根目录 - 邮箱/IPM_SUBTREE/同步问题 (仅限于此计算机)") ||
		!OutlookSyncLog("Outlook - archive/Sync Issues (This computer only)") || OutlookSyncLog("Outlook - archive/同步问题") ||
		OutlookSyncLog("Outlook - archive/客户/同步问题 (仅限于此计算机)") {
		t.Fatal("同步日志与自定义文件夹混淆")
	}
}
