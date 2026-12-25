//go:build windows

package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"omnimail/internal/events"
)

func TestWindowsToastXMLKeepsMailMetadataAsText(t *testing.T) {
	const title = "发件人 & '名字'"
	const subtitle = `账号 · <text>& "主题"</text>`
	const logoPath = `C:\Users\demo\AppData\Local\OmniMail\toast-icon-dark.png`
	target := events.OpenMailIntent{ProfileID: "personal", AccountID: "acc-1", MailID: "msg-test"}
	payload, err := windowsToastXML(toastMessage{title: title, body: subtitle, target: target}, logoPath)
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
	if doc.Binding.Image == nil || doc.Binding.Image.Placement != "appLogoOverride" || doc.Binding.Image.Src != logoPath {
		t.Fatalf("通知未附带预期品牌图标：%+v", doc.Binding.Image)
	}
	if doc.ActivationType != "foreground" || doc.Launch != toastURI(target) || !strings.Contains(string(payload), "&amp;") {
		t.Fatalf("通知激活参数缺失或未按 XML 转义：%s", payload)
	}
	wakeOnly, err := windowsToastXML(toastMessage{title: "测试"}, "")
	var wakeDoc windowsToastDocument
	if err != nil || xml.Unmarshal(wakeOnly, &wakeDoc) != nil || wakeDoc.ActivationType != "foreground" || wakeDoc.Launch != "omnimail://open" || wakeDoc.Binding.Image != nil {
		t.Fatalf("无邮件且无图标通知应仅唤醒且不含 image：%s", wakeOnly)
	}
}

func TestEnsureWindowsToastIconFileWritesLightAndDarkPNG(t *testing.T) {
	dir := t.TempDir()
	lightPath, err := ensureWindowsToastIconFile(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(lightPath) != "toast-icon-light.png" {
		t.Fatalf("浅色图标文件名不符：%s", lightPath)
	}
	lightBytes, err := os.ReadFile(lightPath)
	if err != nil || !bytes.Equal(lightBytes, appIconForTheme(false)) {
		t.Fatalf("浅色图标内容不匹配：err=%v len=%d", err, len(lightBytes))
	}

	darkPath, err := ensureWindowsToastIconFile(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(darkPath) != "toast-icon-dark.png" {
		t.Fatalf("深色图标文件名不符：%s", darkPath)
	}
	darkBytes, err := os.ReadFile(darkPath)
	if err != nil || !bytes.Equal(darkBytes, appIconForTheme(true)) {
		t.Fatalf("深色图标内容不匹配：err=%v len=%d", err, len(darkBytes))
	}

	// 再次调用应保持幂等且不残留临时文件。
	if again, err := ensureWindowsToastIconFile(dir, true); err != nil || again != darkPath {
		t.Fatalf("重复落盘应幂等返回相同路径：%q err=%v", again, err)
	}
	if _, err := os.Stat(darkPath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("不应残留临时文件：%v", err)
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
	cases := map[int32]string{1: "设置 → 系统 → 通知", 2: "设置 → 系统 → 通知", 3: "设备管理策略", 4: "应用通知配置异常", -1: "未能显示该通知"}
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
	logo := filepath.Join(t.TempDir(), "toast-icon-dark.png")
	payload, err := windowsToastXML(toastMessage{title: "测试 &", body: "品牌图标"}, logo)
	if err != nil {
		t.Fatal(err)
	}
	xmlDoc, err := loadToastDocument(string(payload))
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

func TestWindowsToastCOMActivatorCallbackAndLifecycle(t *testing.T) {
	gotCh := make(chan string, 1)
	stop := startDesktopToastActivator(func(invokedArgs string) {
		gotCh <- invokedArgs
	})
	defer stop()

	var factoryPtr uintptr
	if hr := toastFactoryQueryInterface(uintptr(unsafe.Pointer(toastClassFactoryObj)), &iidIClassFactory, &factoryPtr); hr != comSOK || factoryPtr == 0 {
		t.Fatalf("IClassFactory QueryInterface 失败: 0x%x", hr)
	}
	var activatorPtr uintptr
	if hr := toastFactoryCreateInstance(factoryPtr, 0, &iidNotificationActivationCallback, &activatorPtr); hr != comSOK || activatorPtr == 0 {
		t.Fatalf("IClassFactory CreateInstance 失败: 0x%x", hr)
	}
	want := toastURI(events.OpenMailIntent{ProfileID: "personal", AccountID: "acc-1", MailID: "msg-9"})
	rawPtr, err := windows.UTF16PtrFromString(want)
	if err != nil {
		t.Fatal(err)
	}
	if hr := toastActivatorActivate(activatorPtr, nil, rawPtr, 0, 0); hr != comSOK {
		t.Fatalf("INotificationActivationCallback Activate 返回异常: 0x%x", hr)
	}
	select {
	case got := <-gotCh:
		if got != want {
			t.Fatalf("回调参数不匹配: got=%q want=%q", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("等待 COM 激活回调超时")
	}

	if !isToastCOMActivatorLaunch([]string{toastCOMActivatorFlag, "-Embedding"}) || isToastCOMActivatorLaunch([]string{"--autostart"}) {
		t.Fatal("COM 激活进程启动标志判定异常")
	}
}
