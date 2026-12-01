package otp

import (
	"regexp"
	"strings"
	"time"

	"omnimail/internal/mailproto"
)

const maxStateRunes = 2000

type ExtractInput struct {
	Folder, Headers, Subject, SenderName, SenderEmail, BodyText, BodyHTML string
	IsNew, IsIncremental                                                  bool
	ReceivedAt, Now                                                       time.Time
}

var (
	otpLabel          = regexp.MustCompile(mailproto.OTPLabelPattern)
	bulkHeader        = regexp.MustCompile(`(?im)^(?:List-Unsubscribe|List-Id)\s*:|^Precedence\s*:\s*(?:bulk|list)\b`)
	privateLink       = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s<>]+|[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	quotedOrSignature = regexp.MustCompile(`(?m)^(?:--[ \t]*\r?$|>.*$|On .+ wrote:\r?$)`)
)

func ShouldAttemptExtraction(in ExtractInput) bool {
	age := in.now().Sub(in.ReceivedAt)
	if in.Folder != "inbox" || !in.IsNew || !in.IsIncremental || age < 0 || age > 10*time.Minute ||
		bulkHeader.MatchString(limitRunes(in.Headers, 65536)) {
		return false
	}
	if !otpLabel.MatchString(limitRunes(in.Subject, 320)) && !otpLabel.MatchString(plainBody(in)) {
		return false
	}
	state, start := compactState(in)
	return scanCandidates(state[start:], true) != ""
}

func (in ExtractInput) now() time.Time {
	if in.Now.IsZero() {
		return time.Now()
	}
	return in.Now
}

func BuildCompactState(subject, senderName, senderEmail, bodyText, bodyHTML string) string {
	state, _ := compactState(ExtractInput{Subject: subject, SenderName: senderName, SenderEmail: senderEmail, BodyText: bodyText, BodyHTML: bodyHTML})
	return state
}

func compactState(in ExtractInput) (state string, contentStart int) {
	body := plainBody(in)
	if idx := quotedOrSignature.FindStringIndex(body); idx != nil {
		body = body[:idx[0]]
	}
	from := "From: " + cleanText(in.SenderName, 80)
	if domain := senderDomain(in.SenderEmail); domain != "" {
		from += " (" + domain + ")"
	}
	from += "\nSubject: "
	state = from + cleanText(in.Subject, 320) + "\nBody: " + cleanText(body, maxStateRunes)
	return limitRunes(state, maxStateRunes), len(from)
}

func plainBody(in ExtractInput) string {
	body := limitRunes(in.BodyText, maxStateRunes)
	if strings.TrimSpace(body) == "" {
		return limitRunes(mailproto.StripHTMLToText(limitRunes(in.BodyHTML, 32_000)), maxStateRunes)
	}
	return body
}

func senderDomain(email string) string {
	_, domain, ok := strings.Cut(limitRunes(email, 254), "@")
	if !ok || strings.ContainsAny(domain, " \r\n\t@/") {
		return ""
	}
	return strings.ToLower(domain)
}

func cleanText(s string, limit int) string {
	s = privateLink.ReplaceAllString(limitRunes(s, limit), " [link] ")
	return strings.Join(strings.Fields(s), " ")
}

func limitRunes(s string, limit int) string {
	for i := range s {
		if limit == 0 {
			return s[:i]
		}
		limit--
	}
	return s
}
