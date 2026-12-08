package mailimport

import (
	"context"
	"strings"
	"testing"
)

func TestStreamMBOXAndUnescape(t *testing.T) {
	mbox := strings.Join([]string{
		"From alice@example.com Mon Jan 02 15:04:05 2023",
		"Message-ID: <m1@example.com>",
		"From: Alice <alice@example.com>",
		"To: Bob <bob@example.com>",
		"Subject: First MBOX Mail",
		"Date: Mon, 02 Jan 2023 15:04:05 +0800",
		"",
		"Hello first body.",
		">From quoted line should unescape",
		"",
		"From carol@example.com Tue Jan 03 16:05:06 2023",
		"Message-ID: <m2@example.com>",
		"From: Carol <carol@example.com>",
		"To: Bob <bob@example.com>",
		"Subject: Second MBOX Mail",
		"Date: Tue, 03 Jan 2023 16:05:06 +0800",
		"",
		"Second body content.",
		"",
	}, "\r\n")

	var msgs [][]byte
	err := StreamMBOX(context.Background(), strings.NewReader(mbox), MaxSingleMessageBytes, func(_ int, raw []byte) error {
		msgs = append(msgs, raw)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamMBOX failed: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if !strings.Contains(string(msgs[0]), "\nFrom quoted line should unescape") {
		t.Fatalf("expected >From to be unescaped, got: %s", string(msgs[0]))
	}
	if !strings.Contains(string(msgs[1]), "Second body content.") {
		t.Fatalf("unexpected second message: %s", string(msgs[1]))
	}
}
