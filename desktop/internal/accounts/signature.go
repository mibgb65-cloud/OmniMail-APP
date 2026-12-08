package accounts

import (
	"strings"

	"omnimail/internal/security"
)

func applySignatureUpdate(cur *EmailAccountDTO, req UpdateRequest) {
	if req.Signature != nil {
		cur.Signature = *req.Signature
	}
	if req.SignatureHTML != nil {
		cur.SignatureHTML = security.SanitizeSignatureHTML(*req.SignatureHTML)
		if req.Signature == nil || strings.TrimSpace(cur.Signature) == "" {
			cur.Signature = security.SignatureHTMLToPlainText(cur.SignatureHTML)
		}
		return
	}
	if req.Signature != nil && strings.TrimSpace(*req.Signature) == "" {
		cur.SignatureHTML = ""
	}
}
