package main

import (
	"path/filepath"
	"strings"
	"testing"

	"omnimail/internal/events"
)

func TestExtractNotificationIntentAndLegacyActivations(t *testing.T) {
	target := events.OpenMailIntent{ProfileID: "personal", AccountID: "acc-12", MailID: "msg-a_b"}
	intent := extractLaunchIntent([]string{`"` + toastURI(target) + `"`})
	if intent.OpenMail == nil || *intent.OpenMail != target || intent.WakeOnly {
		t.Fatal("邮件通知目标未解析")
	}
	if got := extractLaunchIntent([]string{wakeToastURI}); !got.WakeOnly || got.OpenMail != nil {
		t.Fatal("仅唤醒协议不应带有邮件目标")
	}
	for _, ext := range []string{".eml", ".ics"} {
		path := filepath.Join(t.TempDir(), "mail"+ext)
		got := extractLaunchIntent([]string{"mailto:alice@example.test", path})
		if got.MailtoURL == "" || got.FilePath != path {
			t.Fatal("原有 mailto 或文件关联回归")
		}
	}
}

func TestNotificationIntentRejectsInjectionAndOversizedParameters(t *testing.T) {
	const good = "omnimail://open-mail?profile=personal&account=a&mail=m"
	bad := []string{
		good + "&mail=other", good + "&subject=test", good + "#x", good + "%0a",
		good + "%2541", good + "%00", good + "%2f..", good + "%3Fx", good + "%22", good + ";mail=other",
		"\n" + good, good + strings.Repeat("x", 129), good + strings.Repeat("a", 1500),
		"omnimail://u@open-mail?profile=a&account=b&mail=c",
		"omnimail://open-mail:443?profile=a&account=b&mail=c",
		"omnimail://open-mail/path?profile=a&account=b&mail=c",
		"omnimail://open-mail?profile=a&account=b&mail=邮件",
		"omnimail://open?mail=a",
	}
	for i, input := range bad {
		got := extractLaunchIntent([]string{input})
		if got.OpenMail != nil || got.WakeOnly {
			t.Errorf("非法协议输入 #%d 未被拦截", i)
		}
	}
}

func TestNotificationBeforeBootstrapIsConsumedOnce(t *testing.T) {
	target := events.OpenMailIntent{ProfileID: "personal", AccountID: "account", MailID: "mail"}
	root := t.TempDir()
	svc := NewDesktopService(&DesktopStateStore{configRoot: root, localRoot: root}, LaunchIntent{MailtoURL: "mailto:test@example.test"})
	svc.forwardLaunchIntent(nil, LaunchIntent{OpenMail: &target})
	first := svc.GetBootstrapState().LaunchIntent
	if first.MailtoURL == "" || first.OpenMail == nil || *first.OpenMail != target {
		t.Fatal("早到的第二实例意图未与冷启动载荷合并")
	}
	if second := svc.GetBootstrapState().LaunchIntent; second.OpenMail != nil || second.MailtoURL != "" {
		t.Fatal("启动意图只能消费一次")
	}
}

func TestNotificationProtocolCannotInjectOtherLaunchCommands(t *testing.T) {
	args := []string{"OmniMail.exe", toastActivationFlag, wakeToastURI, "--quit-existing", "--silent-tray"}
	if isQuitExistingRequest(args) || shouldHideMainWindowOnBoot(args, DesktopPreferences{}) ||
		extractLaunchIntent(args).WakeOnly {
		t.Fatal("协议激活的多余参数不能触发退出、隐藏或邮件跳转")
	}
}

func TestToastActivationTrailingSlashAndCOMArgParsing(t *testing.T) {
	target := events.OpenMailIntent{ProfileID: "personal", AccountID: "acc-7", MailID: "msg-42"}
	withSlash := "omnimail://open-mail/?profile=personal&account=acc-7&mail=msg-42"
	got := parseToastActivationArg(withSlash)
	if got.OpenMail == nil || *got.OpenMail != target || got.WakeOnly {
		t.Fatalf("带尾斜杠的跳转 URI 应正常解析: %+v", got)
	}
	if wake := parseToastActivationArg(wakeToastURI + "/"); !wake.WakeOnly || wake.OpenMail != nil {
		t.Fatalf("带尾斜杠的唤醒 URI 应正常解析: %+v", wake)
	}
	if bad := parseToastActivationArg("omnimail://open-mail?profile=a&account=b&mail=c\n--quit"); bad.OpenMail != nil || bad.WakeOnly {
		t.Fatalf("含控制字符的回调参数必须拒绝: %+v", bad)
	}
	comArgs := []string{"OmniMail.exe", "--toast-com-activator", "-Embedding"}
	if isSilentAutostart(comArgs) || shouldHideMainWindowOnBoot(comArgs, DesktopPreferences{SilentStartToTray: true}) || isQuitExistingRequest(comArgs) {
		t.Fatal("COM 激活冷启动参数不应触发静默隐藏或退出")
	}
}

func TestMailtoLengthAndExternalOpenArgHandling(t *testing.T) {
	longBody := strings.Repeat("%E4%BD%A0%E5%A5%BD", 300) // > 1024 字节但 <= 8192 字节
	longMailto := "mailto:hello@suyoua.com?subject=OmniMail%20Feedback&body=" + longBody
	if got := extractLaunchIntent([]string{longMailto}); got.MailtoURL != longMailto {
		t.Fatalf("合法长 mailto URL 不应被截断丢弃，实际：%q", got.MailtoURL)
	}
	tooLong := "mailto:hello@suyoua.com?body=" + strings.Repeat("a", maxMailtoURLLength)
	if got := extractLaunchIntent([]string{tooLong}); got.MailtoURL != "" {
		t.Fatal("超过 8192 字节的超大 mailto 必须被拒绝")
	}
	if got := extractLaunchIntent([]string{"mailto:hello@suyoua.com\n--quit-existing"}); got.MailtoURL != "" {
		t.Fatal("包含控制字符的 mailto 参数必须被拒绝")
	}

	root := t.TempDir()
	svc := NewDesktopService(&DesktopStateStore{configRoot: root, localRoot: root}, LaunchIntent{})
	svc.handleExternalOpenArg(nil, "https://apps.suyoua.com/#contact")
	if svc.pendingWake || svc.pendingIntent.HasAction() {
		t.Fatal("非 mailto/omnimail/邮件文件的无关参数不应唤醒或污染启动意图")
	}

	svc.handleExternalOpenArg(nil, longMailto)
	if !svc.pendingWake {
		t.Fatal("macOS URL 激活在窗口就绪前应标记 pendingWake")
	}
	if first := svc.GetBootstrapState().LaunchIntent; first.MailtoURL != longMailto {
		t.Fatalf("冷启动阶段收到的 Apple Event URL 应合并进一次性引导载荷，实际：%+v", first)
	}
}
