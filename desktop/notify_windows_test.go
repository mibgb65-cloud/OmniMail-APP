//go:build windows

package main

import (
	"encoding/xml"
	"runtime"
	"strings"
	"testing"

	"omnimail/internal/events"
)

func TestWindowsToastXMLKeepsMailMetadataAsText(t *testing.T) {
	const title = "发件人 & '名字'"
	const subtitle = `账号 · <text>& "主题"</text>`
	target := events.OpenMailIntent{ProfileID: "personal", AccountID: "acc-1", MailID: "msg-test"}
	payload, err := windowsToastXML(toastMessage{title: title, body: subtitle, target: target})
	if err != nil {
		t.Fatal(err)
	}
	var doc windowsToastDocument
	if err := xml.Unmarshal(payload, &doc); err != nil {
		t.Fatal(err)
	}
	text := doc.Binding.Text
	if doc.Binding.Template != "ToastGeneric" || len(text) != 2 || text[0] != title || text[1] != subtitle {
		t.Fatalf("通知中的文本未按字面量还原：%+v", doc.Binding)
	}
	if doc.ActivationType != "protocol" || doc.Launch != toastURI(target) || !strings.Contains(string(payload), "&amp;") {
		t.Fatalf("通知激活参数缺失或未按 XML 转义：%s", payload)
	}
	wakeOnly, err := windowsToastXML(toastMessage{title: "测试"})
	var wakeDoc windowsToastDocument
	if err != nil || xml.Unmarshal(wakeOnly, &wakeDoc) != nil || wakeDoc.ActivationType != "protocol" || wakeDoc.Launch != "omnimail://open" {
		t.Fatalf("无邮件通知应仅唤醒：%s", wakeOnly)
	}
}

func TestLimitToastTextPreservesUnicode(t *testing.T) {
	if got := limitToastText("  苹果🍏邮箱  ", 3); got != "苹果🍏…" {
		t.Fatalf("Unicode 截断结果不符：%q", got)
	}
	if got := limitToastText("  邮件  ", 2); got != "邮件" {
		t.Fatalf("长度在边界内不应添加省略号：%q", got)
	}
}

func TestWindowsToastSettingsProvideActionableFeedback(t *testing.T) {
	if windowsToastSettingError(0) != nil {
		t.Fatal("允许通知的设置不能产生错误")
	}
	cases := map[int32]string{1: "设置 → 系统 → 通知", 2: "设置 → 系统 → 通知", 3: "设备管理策略", 4: "注册清单", -1: "未接受"}
	for code, want := range cases {
		if got := windowsToastSettingError(code); !strings.Contains(got.Error(), want) {
			t.Errorf("退出码 %d 未返回预期提示：%v", code, got)
		}
	}
}

func TestWinRTToastFactoriesAndXMLABI(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := toastRoInit.Call(1)
	if int32(hr) >= 0 {
		defer toastRoClose.Call()
	} else if uint32(hr) != 0x80010106 {
		t.Fatalf("无法初始化 WinRT：0x%08x", uint32(hr))
	}
	manager, err := getToastFactory("Windows.UI.Notifications.ToastNotificationManager", &iidToastManager)
	if err != nil {
		t.Fatal("WinRT 通知管理器工厂接口不可用", err)
	}
	defer manager.release()
	xmlDoc, err := loadToastDocument(`<toast activationType="protocol" launch="omnimail://open"><visual><binding template="ToastGeneric"><text>测试 &amp;</text></binding></visual></toast>`)
	if err != nil {
		t.Fatal("WinRT XmlDocument 加载失败", err)
	}
	defer xmlDoc.release()
	notification, err := createWindowsToast(xmlDoc)
	if err != nil {
		t.Fatal("WinRT ToastNotification 创建失败", err)
	}
	notification.release()
}
