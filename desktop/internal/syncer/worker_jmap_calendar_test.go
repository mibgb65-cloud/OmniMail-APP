package syncer

import (
	"io"
	"strings"
	"testing"

	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
)

func TestJMAPCalendarInlineAndBlob(t *testing.T) {
	email := jmap.Email{
		BodyStructure: &jmap.BodyPart{Type: "multipart/alternative", SubParts: []jmap.BodyPart{
			{Type: "text/calendar", PartID: "invite", BlobID: "blob"},
		}},
		BodyValues: map[string]jmap.BodyValue{"invite": {Value: "inline"}},
	}
	p := parsedJMAPEmail(email)
	if p.RawICS != "inline" || p.ICSFilename != "invite.ics" {
		t.Fatalf("未识别内联日程：%q %q", p.RawICS, p.ICSFilename)
	}
	email.BodyValues["invite"] = jmap.BodyValue{Value: "partial", IsTruncated: true}
	p = parsedJMAPEmail(email)
	setJMAPCalendar(email, p, func(part jmap.BodyPart, name string) string {
		if part.BlobID != "blob" || name != "invite.ics" {
			t.Fatalf("附件标识不符：%q %q", part.BlobID, name)
		}
		return "complete"
	})
	if p.RawICS != "complete" {
		t.Fatalf("未回退下载完整日程：%q", p.RawICS)
	}
	if got := readJMAPCalendar(io.NopCloser(strings.NewReader(strings.Repeat("x", mailproto.MaxCalendarICSBytes+1))), -1); got != "" {
		t.Fatal("不应接受未声明长度的超大附件")
	}
}
