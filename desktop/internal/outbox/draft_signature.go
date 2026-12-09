package outbox

import (
	"database/sql"
	"html"
	"strings"

	"omnimail/internal/security"
)

type accountSignature struct {
	Plain string
	HTML  string
}

func queryAccountSignatureData(db *sql.DB, accountID string) accountSignature {
	var plain, rawHTML string
	_ = db.QueryRow(`SELECT signature, signature_html FROM accounts WHERE id = ?`, accountID).Scan(&plain, &rawHTML)
	cleanHTML := security.SanitizeSignatureHTML(rawHTML)
	cleanPlain := strings.TrimSpace(plain)
	if cleanPlain == "" && cleanHTML != "" {
		cleanPlain = security.SignatureHTMLToPlainText(cleanHTML)
	}
	return accountSignature{
		Plain: cleanPlain,
		HTML:  cleanHTML,
	}
}

func plainTextToComposeDivHTML(text string) string {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(normalized) == "" {
		return ""
	}
	lines := strings.Split(normalized, "\n")
	var b strings.Builder
	for _, line := range lines {
		if line == "" {
			b.WriteString("<div><br /></div>")
		} else {
			b.WriteString("<div>")
			b.WriteString(html.EscapeString(line))
			b.WriteString("</div>")
		}
	}
	return b.String()
}

func buildSignatureBlockHTML(accountID string, sig accountSignature) string {
	inner := sig.HTML
	if inner == "" && sig.Plain != "" {
		inner = plainTextToComposeDivHTML(sig.Plain)
	}
	if inner == "" {
		return ""
	}
	return `<div data-omnimail-signature="1" data-account-id="` +
		html.EscapeString(strings.TrimSpace(accountID)) +
		`"><div>-- </div>` + inner + `</div>`
}

func appendAccountSignatureToDraft(db *sql.DB, draft *ComposeDraftState) {
	sig := queryAccountSignatureData(db, draft.AccountID)
	if sig.Plain == "" && sig.HTML == "" {
		return
	}
	if strings.Contains(draft.BodyHTML, `data-omnimail-signature="1"`) {
		return
	}
	if sig.Plain != "" && strings.Contains(draft.Body, sig.Plain) && sig.HTML == "" {
		return
	}

	sigBlockHTML := buildSignatureBlockHTML(draft.AccountID, sig)
	if draft.Mode == "forward" && strings.TrimSpace(draft.Body) != "" {
		quotedPlain := strings.TrimLeft(draft.Body, "\r\n")
		draft.Body = "\n\n-- \n" + sig.Plain + "\n\n" + quotedPlain
		if sigBlockHTML != "" {
			draft.BodyHTML = "<div><br /></div><div><br /></div>" + sigBlockHTML + "<div><br /></div>" + plainTextToComposeDivHTML(quotedPlain)
		}
		return
	}

	existingBody := draft.Body
	if strings.TrimSpace(existingBody) == "" {
		draft.Body = "\n\n-- \n" + sig.Plain
		if sigBlockHTML != "" {
			draft.BodyHTML = "<div><br /></div><div><br /></div>" + sigBlockHTML
		}
		return
	}

	draft.Body = existingBody + "\n\n-- \n" + sig.Plain
	if sigBlockHTML != "" {
		baseHTML := strings.TrimSpace(draft.BodyHTML)
		if baseHTML == "" {
			baseHTML = plainTextToComposeDivHTML(existingBody)
		}
		draft.BodyHTML = baseHTML + "<div><br /></div>" + sigBlockHTML
	}
}
