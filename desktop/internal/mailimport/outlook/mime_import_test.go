package outlook

import (
	"errors"
	"testing"

	"github.com/emersion/go-message/mail"
	"omnimail/internal/mailproto"
)

func TestOutlookArchiveIdentityAndEmbeddedMail(t *testing.T) {
	const originalID = "client@example.test@relay.example.test"
	makeCopy := func(text string) Item {
		t.Helper()
		var child, parent Item
		var header mail.Header
		header.SetMessageID(originalID)
		data := mailproto.BuildMessageInput{BodyHTML: "<p>" + text + "</p>", Attachments: []mailproto.OutgoingAttachment{
			{Filename: "details.txt", MimeType: "text/plain", Data: []byte("attached text")},
		}}
		originalKey := fingerprint(header, data, nil)
		if err := child.encode(header, data, nil, 1<<20); err != nil || child.Key != originalKey {
			t.Fatal("规范化邮件编号改变了旧版指纹", err)
		}
		content := mailproto.BuildMessageInput{BodyText: "outer", Attachments: []mailproto.OutgoingAttachment{
			{Filename: "forward.eml", MimeType: "message/rfc822", Data: child.Raw},
		}}
		if err := parent.encode(mail.Header{}, content, map[int]string{0: child.Key}, 1<<20); err != nil {
			t.Fatal(err)
		}
		return parent
	}
	one, two, other := makeCopy("nested"), makeCopy("nested"), makeCopy("changed")
	if one.Key == "" || one.Key != two.Key || one.Key == other.Key {
		t.Fatal("嵌套邮件指纹未随内容稳定生成")
	}
	for _, item := range []Item{one, two} {
		outer, err := mailproto.ParseRawMessage(item.Raw)
		if err != nil || outer.RFCMessageID != "pst."+one.Key+"@omnimail.invalid" || len(outer.Attachments) != 1 {
			t.Fatal("外层邮件无法读回", err)
		}
		part := outer.Attachments[0]
		inner, err := mailproto.ParseRawMessage(part.Data)
		if err != nil || part.Filename != "forward.eml" || part.MimeType != "message/rfc822" || inner.BodyText != "nested" ||
			inner.RFCMessageID != mailproto.ArchiveMessageID(originalID) || len(inner.Attachments) != 1 || string(inner.Attachments[0].Data) != "attached text" {
			t.Fatal("嵌入的邮件或附件未完整保留", err)
		}
	}
}

func TestOutlookEmbeddedLimits(t *testing.T) {
	p := fields{depth: 5}
	if _, err := p.embeddedMessage(t.Context(), nil, 1<<20); !errors.Is(err, errSize) {
		t.Fatal("未限制附件递归层级")
	}
	p.depth = 0
	if _, err := p.embeddedMessage(t.Context(), nil, 0); !errors.Is(err, errSize) {
		t.Fatal("未限制嵌套附件总大小")
	}
	item := Item{Incomplete: true}
	if err := item.encode(mail.Header{}, mailproto.BuildMessageInput{}, nil, 1<<20); err == nil {
		t.Fatal("只有不可用附件的空邮件被导入")
	}
	if err := item.encode(mail.Header{}, mailproto.BuildMessageInput{BodyText: "body"}, nil, 1<<20); err != nil || len(item.Raw) == 0 {
		t.Fatal("附件不可用时丢失了可读正文", err)
	}
}
