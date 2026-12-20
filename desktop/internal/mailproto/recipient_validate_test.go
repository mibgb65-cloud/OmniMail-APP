package mailproto

import (
	"strings"
	"testing"

	"omnimail/internal/apperr"
)

func TestIsValidEmailAddress(t *testing.T) {
	valid := []string{
		"alice@example.com",
		"Bob.Smith+tag@sub.corp.example.org",
		"user_1@a-b.co",
	}
	for _, addr := range valid {
		if !IsValidEmailAddress(addr) {
			t.Errorf("expected %q to be valid", addr)
		}
	}

	invalid := []string{
		"",
		"   ",
		"noreply",
		"user@",
		"@example.com",
		"user@localhost",
		"user@example..com",
		"user@.example.com",
		"user@example.com.",
		"user@-example.com",
		"user@example-.com",
		"bad addr@example.com",
		"a@b@example.com",
		"Display Name <alice@example.com>",
	}
	for _, addr := range invalid {
		if IsValidEmailAddress(addr) {
			t.Errorf("expected %q to be invalid", addr)
		}
	}
}

func TestResolveReplyTargets(t *testing.T) {
	t.Run("prefers valid Reply-To over From", func(t *testing.T) {
		raw := "From: NoReply <noreply@corp.com>\r\nReply-To: =?UTF-8?B?5a6i5pyN?= <support@corp.com>\r\n"
		got := FormatReplyTargetList(ResolveReplyTargets(raw, "NoReply", "noreply@corp.com"))
		if len(got) != 1 || got[0] != "客服 <support@corp.com>" {
			t.Fatalf("unexpected reply targets: %+v", got)
		}
	})

	t.Run("falls back to valid From when Reply-To is invalid", func(t *testing.T) {
		raw := "Reply-To: invalid-address\r\nFrom: Alice <alice@example.com>\r\n"
		got := FormatReplyTargetList(ResolveReplyTargets(raw, "Alice", "alice@example.com"))
		if len(got) != 1 || got[0] != "Alice <alice@example.com>" {
			t.Fatalf("expected fallback to From, got %+v", got)
		}
	})

	t.Run("returns empty when both Reply-To and From are invalid or missing", func(t *testing.T) {
		raw := "Reply-To: System <>\r\nFrom: mailer-daemon\r\n"
		got := FormatReplyTargetList(ResolveReplyTargets(raw, "System", "noreply"))
		if len(got) != 0 {
			t.Fatalf("expected empty reply targets, got %+v", got)
		}
	})

	t.Run("handles folded multi-recipient Reply-To and deduplicates", func(t *testing.T) {
		raw := "Reply-To: \"Doe, John\" <john@example.com>,\r\n\tbad-token, alice@example.com, JOHN@example.com\r\n"
		got := FormatReplyTargetList(ResolveReplyTargets(raw, "Fallback", "fallback@example.com"))
		if len(got) != 2 || got[0] != `"Doe, John" <john@example.com>` || got[1] != "alice@example.com" {
			t.Fatalf("unexpected folded Reply-To targets: %+v", got)
		}
	})
}

func TestValidateOutgoingRecipientsAndBuildRFC5322(t *testing.T) {
	cases := [][]string{
		nil,
		{""},
		{"noreply"},
		{"System <>"},
		{"broken@"},
		{"user@localhost"},
	}
	for _, to := range cases {
		if _, _, _, err := ValidateOutgoingRecipients(to, nil, nil); apperr.CodeOf(err) != apperr.CodeInvalidInput {
			t.Errorf("ValidateOutgoingRecipients(%v) expected ERR_INVALID_INPUT, got %v", to, err)
		}
		if _, err := BuildRFC5322(BuildMessageInput{
			FromEmail: "me@example.com",
			To:        to,
			Subject:   "Test",
			BodyText:  "Hello",
		}); err == nil || !strings.Contains(err.Error(), "请至少填写一位有效收件人") {
			t.Errorf("BuildRFC5322(%v) expected invalid recipient error, got %v", to, err)
		}
	}

	to, cc, bcc, err := ValidateOutgoingRecipients(
		[]string{"noreply"},
		[]string{"Carol <carol@example.com>"},
		nil,
	)
	if err != nil || len(to) != 0 || len(cc) != 1 || len(bcc) != 0 || cc[0].Address != "carol@example.com" {
		t.Fatalf("expected valid Cc recipient to pass, got to=%v cc=%v bcc=%v err=%v", to, cc, bcc, err)
	}
}
