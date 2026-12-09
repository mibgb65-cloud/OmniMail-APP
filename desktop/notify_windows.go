//go:build windows

package main

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const windowsToastAppID = "OmniMail"

var (
	toastShell32         = windows.NewLazySystemDLL("shell32.dll")
	toastSetProcessAUMID = toastShell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	registerToastOnce    = sync.OnceValue(registerWindowsToastApp)
)

func registerDesktopActivation() {
	if p, err := windows.UTF16PtrFromString(windowsToastAppID); err == nil {
		_, _, _ = toastSetProcessAUMID.Call(uintptr(unsafe.Pointer(p)))
	}
	_ = registerToastOnce()
}

func showSystemToast(ctx context.Context, msg toastMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := registerToastOnce(); err != nil {
		return errors.New("无法在 Windows 注册 OmniMail 通知或点击协议，请检查当前用户的系统权限")
	}
	iconPath := currentWindowsToastIconPath()
	payload, err := windowsToastXML(msg, iconPath)
	if err != nil {
		return errors.New("无法生成通知内容")
	}
	return submitWindowsToast(ctx, string(payload))
}

func registerWindowsToastApp() error {
	app, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+windowsToastAppID, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer app.Close()
	if err := app.SetStringValue("DisplayName", windowsToastAppID); err != nil {
		return err
	}
	if err := app.SetDWordValue("ShowInSettings", 1); err != nil {
		return err
	}
	if iconPath := currentWindowsToastIconPath(); iconPath != "" {
		_ = app.SetStringValue("IconUri", iconPath)
		_ = app.SetStringValue("IconBackgroundColor", windowsToastIconBGColor)
	}
	if err := app.SetStringValue("CustomActivator", windowsToastActivatorCLSID); err != nil {
		return err
	}
	if err := registerWindowsToastActivatorCOM(); err != nil {
		return err
	}
	return registerWindowsToastProtocol()
}

func registerWindowsToastActivatorCOM() error {
	exe, err := os.Executable()
	if err != nil || strings.ContainsAny(exe, "\"\r\n") {
		return errors.New("无法解析 OmniMail 可执行文件")
	}
	keyPath := `Software\Classes\CLSID\` + windowsToastActivatorCLSID + `\LocalServer32`
	key, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue("", `"`+exe+`" `+toastCOMActivatorFlag)
}

func registerWindowsToastProtocol() error {
	exe, err := os.Executable()
	if err != nil || strings.ContainsAny(exe, "\"\r\n") {
		return errors.New("无法解析 OmniMail 可执行文件")
	}
	const keyPath = `Software\Classes\omnimail`
	key, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.SetStringValue("", "URL:OmniMail"); err != nil {
		return err
	}
	command, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath+`\shell\open\command`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer command.Close()
	if err := command.SetStringValue("", `"`+exe+`" `+toastActivationFlag+` "%1"`); err != nil {
		return err
	}
	return key.SetStringValue("URL Protocol", "")
}

func windowsToastSettingError(setting int32) error {
	switch setting {
	case 0:
		return nil
	case 1, 2:
		return errors.New("Windows 通知已禁用，请在「设置 → 系统 → 通知」中开启通知及 OmniMail 的通知权限")
	case 3:
		return errors.New("Windows 通知被设备管理策略禁用，请联系管理员")
	case 4:
		return errors.New("Windows 通知被应用注册清单禁用，请重新安装 OmniMail 后重试")
	default:
		return errors.New("Windows 未接受这条通知，请检查「设置 → 系统 → 通知」后重试")
	}
}

type windowsToastImage struct {
	Placement string `xml:"placement,attr"`
	Src       string `xml:"src,attr"`
}

type windowsToastDocument struct {
	XMLName        xml.Name `xml:"toast"`
	ActivationType string   `xml:"activationType,attr"`
	Launch         string   `xml:"launch,attr"`
	Binding        struct {
		Template string             `xml:"template,attr"`
		Image    *windowsToastImage `xml:"image,omitempty"`
		Text     []string           `xml:"text"`
	} `xml:"visual>binding"`
}

func windowsToastXML(msg toastMessage, logoPath string) ([]byte, error) {
	doc := windowsToastDocument{ActivationType: "foreground", Launch: toastURI(msg.target)}
	doc.Binding.Template = "ToastGeneric"
	if strings.TrimSpace(logoPath) != "" {
		doc.Binding.Image = &windowsToastImage{Placement: "appLogoOverride", Src: logoPath}
	}
	doc.Binding.Text = []string{limitToastText(msg.title, 120), limitToastText(msg.body, 240)}
	return xml.Marshal(doc)
}
