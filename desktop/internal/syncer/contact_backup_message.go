package syncer

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/mail"
	"strings"
	"time"

	"omnimail/internal/contacts/backup"
)

const backupFolder = "OmniMail Contacts"
const backupHeader = "X-OmniMail-Contacts"
const backupMarker = "encrypted-v1"
const maxBackupMail = 12 << 20

func contactMessage(data []byte) []byte {
	return contactEnvelope(data, backupMarker, backupFolder)
}

func contactEnvelope(data []byte, marker, subject string) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&buf, "Message-ID: <%s@omnimail.invalid>\r\n", rand.Text())
	buf.WriteString("From: OmniMail <noreply@omnimail.invalid>\r\n")
	fmt.Fprintf(&buf, "Subject: %s\r\n", subject)
	fmt.Fprintf(&buf, "%s: %s\r\n", backupHeader, marker)
	buf.WriteString("MIME-Version: 1.0\r\nContent-Type: application/octet-stream\r\n")
	buf.WriteString("Content-Disposition: attachment; filename=contacts.omc\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	encoded := base64.StdEncoding.EncodeToString(data)
	for len(encoded) > 0 {
		n := min(76, len(encoded))
		buf.WriteString(encoded[:n])
		buf.WriteString("\r\n")
		encoded = encoded[n:]
	}
	return buf.Bytes()
}

func readContactEnvelope(raw []byte, marker string) ([]byte, error) {
	if len(raw) > maxBackupMail {
		return nil, backupReadError
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil || msg.Header.Get(backupHeader) != marker || !strings.EqualFold(msg.Header.Get("Content-Transfer-Encoding"), "base64") {
		return nil, backupReadError
	}
	decoder := base64.NewDecoder(base64.StdEncoding, msg.Body)
	payload, err := io.ReadAll(io.LimitReader(decoder, int64(backup.MaxEncrypted)+1))
	if err != nil || len(payload) == 0 || len(payload) > backup.MaxEncrypted {
		return nil, backupReadError
	}
	return payload, nil
}
