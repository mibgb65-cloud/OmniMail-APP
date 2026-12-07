package syncer

import (
	"context"
	"io"
	"strings"
	"time"

	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
)

func (s *jmapSync) loadJMAPCalendar(e jmap.Email, parsed *mailproto.ParsedEmail) {
	if parsed.RawICS != "" {
		return
	}
	ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
	defer cancel()
	setJMAPCalendar(e, parsed, func(part jmap.BodyPart, filename string) string {
		body, total, err := s.cli.DownloadBlob(ctx, s.cli.AccountID(), part.BlobID, filename, part.Type)
		if err != nil {
			return ""
		}
		return readJMAPCalendar(body, total)
	})
}

func readJMAPCalendar(body io.ReadCloser, total int64) string {
	defer body.Close()
	if total > mailproto.MaxCalendarICSBytes {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(body, mailproto.MaxCalendarICSBytes+1))
	if err != nil || len(raw) > mailproto.MaxCalendarICSBytes {
		return ""
	}
	return string(raw)
}

func setJMAPCalendar(e jmap.Email, parsed *mailproto.ParsedEmail, download func(jmap.BodyPart, string) string) {
	var parts []jmap.BodyPart
	var visit func(jmap.BodyPart, int)
	visit = func(p jmap.BodyPart, depth int) {
		if depth > 32 || len(parts) >= 32 {
			return
		}
		if strings.EqualFold(strings.TrimSpace(strings.SplitN(p.Type, ";", 2)[0]), "text/calendar") ||
			strings.HasSuffix(strings.ToLower(p.Name), ".ics") {
			parts = append(parts, p)
		}
		if strings.HasPrefix(strings.ToLower(p.Type), "multipart/") {
			for _, child := range p.SubParts {
				visit(child, depth+1)
			}
		}
	}
	if e.BodyStructure != nil {
		visit(*e.BodyStructure, 0)
	}
	for _, group := range [][]jmap.BodyPart{e.TextBody, e.HTMLBody, e.Attachments} {
		for _, p := range group {
			visit(p, 0)
		}
	}
	seen := map[string]bool{}
	for _, part := range parts {
		if part.Size > mailproto.MaxCalendarICSBytes {
			continue
		}
		name := "invite.ics"
		if strings.HasSuffix(strings.ToLower(part.Name), ".ics") {
			name = mailproto.SanitizeFilename(part.Name)
		}
		inline := e.BodyValues[part.PartID]
		if !inline.IsTruncated && len(inline.Value) <= mailproto.MaxCalendarICSBytes && strings.TrimSpace(inline.Value) != "" {
			parsed.RawICS, parsed.ICSFilename = inline.Value, name
			return
		}
		if download == nil || part.BlobID == "" || seen[part.BlobID] || len(seen) >= 3 {
			continue
		}
		seen[part.BlobID] = true
		if text := download(part, name); len(text) <= mailproto.MaxCalendarICSBytes && strings.TrimSpace(text) != "" {
			parsed.RawICS, parsed.ICSFilename = text, name
			return
		}
	}
}
