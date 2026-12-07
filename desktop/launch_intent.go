package main

import (
	"net/url"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/events"
)

const wakeToastURI = "omnimail://open"
const toastActivationFlag = "--toast-activation"
const maxMailtoURLLength = 8192

type LaunchIntent struct {
	MailtoURL string                 `json:"mailtoUrl,omitempty"`
	FilePath  string                 `json:"filePath,omitempty"`
	OpenMail  *events.OpenMailIntent `json:"openMail,omitempty"`
	WakeOnly  bool                   `json:"wakeOnly,omitempty"`
}

func (i LaunchIntent) HasAction() bool {
	return i.MailtoURL != "" || i.FilePath != "" || i.OpenMail != nil || i.WakeOnly
}

func extractLaunchIntent(args []string) LaunchIntent {
	var intent LaunchIntent
	if at := toastActivationIndex(args); at >= 0 {
		// URL 由系统外壳注入 argv；即使引号被拆开，也不能把余下参数当退出或文件命令。
		if len(args) != at+2 {
			return intent
		}
		return parseToastActivationArg(args[at+1])
	}
	for _, raw := range args {
		arg := strings.Trim(strings.TrimSpace(raw), `"`)
		lower := strings.ToLower(arg)
		switch {
		case arg == "" || strings.HasPrefix(arg, "-"):
			continue
		case strings.HasPrefix(lower, "omnimail:"):
			if isWakeToastURI(arg) && !strings.ContainsFunc(raw, unicode.IsControl) {
				intent.WakeOnly = true
			} else if target := parseToastURI(arg); target != nil && !strings.ContainsFunc(raw, unicode.IsControl) {
				intent.OpenMail = target
			}
		case strings.HasPrefix(lower, "mailto:") && len(arg) <= maxMailtoURLLength && !strings.ContainsFunc(arg, unicode.IsControl):
			intent.MailtoURL = arg
		default:
			ext := strings.ToLower(filepath.Ext(arg))
			if (ext == ".eml" || ext == ".ics") && len(arg) <= 512 && filepath.IsAbs(arg) && !strings.ContainsFunc(arg, unicode.IsControl) {
				intent.FilePath = filepath.Clean(arg)
			}
		}
	}
	return intent
}

func (s *DesktopService) handleExternalOpenArg(app *application.App, raw string) {
	if s == nil {
		return
	}
	intent := extractLaunchIntent([]string{raw})
	if !intent.HasAction() {
		return
	}
	if app != nil {
		app.Show()
	}
	s.wakeForActivation()
	s.forwardLaunchIntent(app, intent)
}

func toastActivationIndex(args []string) int {
	for i, arg := range args {
		if arg == toastActivationFlag {
			return i
		}
	}
	return -1
}

func desktopLaunchFlags(args []string) []string {
	if toastActivationIndex(args) >= 0 {
		return nil
	}
	return args
}

func parseToastActivationArg(raw string) LaunchIntent {
	if strings.ContainsFunc(raw, unicode.IsControl) {
		return LaunchIntent{}
	}
	arg := strings.TrimSpace(raw)
	return LaunchIntent{OpenMail: parseToastURI(arg), WakeOnly: isWakeToastURI(arg)}
}

func isWakeToastURI(raw string) bool {
	s := strings.TrimSpace(raw)
	return s == wakeToastURI || s == wakeToastURI+"/"
}

func parseToastURI(raw string) *events.OpenMailIntent {
	if len(raw) > 1024 || strings.Contains(raw, "#") || strings.ContainsFunc(raw, unicode.IsControl) {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "omnimail" || u.Host != "open-mail" || u.User != nil || (u.Path != "" && u.Path != "/") || u.Opaque != "" {
		return nil
	}
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(values) != 3 || len(values["profile"]) != 1 || len(values["account"]) != 1 || len(values["mail"]) != 1 {
		return nil
	}
	target := &events.OpenMailIntent{ProfileID: values.Get("profile"), AccountID: values.Get("account"), MailID: values.Get("mail")}
	if !target.Valid() {
		return nil
	}
	return target
}

func toastURI(target events.OpenMailIntent) string {
	if !target.Valid() {
		return wakeToastURI
	}
	query := url.Values{"profile": {target.ProfileID}, "account": {target.AccountID}, "mail": {target.MailID}}
	return "omnimail://open-mail?" + query.Encode()
}

func (s *DesktopService) forwardLaunchIntent(app *application.App, intent LaunchIntent) {
	s.mu.Lock()
	if !s.bootstrapRead {
		// 第二实例可能先于 WebView 监听器，合并到一次性引导载荷而非提前广播。
		if intent.OpenMail != nil {
			s.pendingIntent.OpenMail = intent.OpenMail
		}
		if intent.MailtoURL != "" {
			s.pendingIntent.MailtoURL = intent.MailtoURL
		}
		if intent.FilePath != "" {
			s.pendingIntent.FilePath = intent.FilePath
		}
		s.pendingIntent.WakeOnly = s.pendingIntent.WakeOnly || intent.WakeOnly
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	emitLaunchIntent(app, intent)
}
