package content

import (
	"encoding/json"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

func SecurityJSON(parsed *mailproto.ParsedEmail) string {
	var rtEmails, attExts, attNames []string
	for _, rt := range parsed.ReplyTo {
		rtEmails = append(rtEmails, rt.Email)
	}
	for _, a := range parsed.Attachments {
		attExts = append(attExts, a.Ext)
		attNames = append(attNames, a.Filename)
	}
	warn := security.EvaluatePhishing(security.PhishingCheckInput{
		SenderName:      parsed.Sender.Name,
		SenderEmail:     parsed.Sender.Email,
		ReplyToEmails:   rtEmails,
		RawHeaders:      parsed.RawHeaders,
		BodyHTML:        parsed.BodyHTML,
		AttachmentExts:  attExts,
		AttachmentNames: attNames,
	})
	if warn == nil {
		return ""
	}
	b, err := json.Marshal(warn)
	if err != nil {
		return ""
	}
	return string(b)
}

func MeetingJSON(parsed *mailproto.ParsedEmail, accountEmail string) string {
	if parsed == nil || parsed.RawICS == "" {
		return ""
	}
	inv, err := mailproto.ParseICSInvite(parsed.RawICS, parsed.ICSFilename, accountEmail, parsed.BodyText)
	if err != nil || inv == nil {
		return ""
	}
	b, err := json.Marshal(inv)
	if err != nil {
		return ""
	}
	return string(b)
}
