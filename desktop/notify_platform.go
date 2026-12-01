package main

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"omnimail/services"
)

func showPrivacySystemToast(ctx context.Context, title, subtitle string) error {
	return showSystemToast(ctx, toastMessage{title: title, body: subtitle})
}

func formatMailToast(ev services.NotifyMailEvent, count int, tags []string) (string, string) {
	prefix := ""
	if count == 1 {
		if ev.AccountTag != "" {
			prefix = ev.AccountTag + " · "
		}
		return "新邮件 · " + ev.Sender, prefix + ev.Subject
	}
	if len(tags) > 0 {
		prefix = strings.Join(tags[:min(3, len(tags))], "、")
		if len(tags) > 3 {
			prefix += fmt.Sprintf(" 等 %d 个邮箱", len(tags))
		}
		prefix += " · "
	}
	return fmt.Sprintf("收到 %d 封新邮件", count), prefix + "最新：" + ev.Sender + " - " + ev.Subject
}

func limitToastText(text string, maxRunes int) string {
	text = strings.TrimSpace(text)
	n := 0
	for pos := range text {
		if n == maxRunes {
			return text[:pos] + "…"
		}
		n++
	}
	return text
}

func sanitizeNotificationArg(raw string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return ' '
		}
		return r
	}, raw))
}

func appleScriptLiteral(text string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(sanitizeNotificationArg(text))
	return `"` + escaped + `"`
}
