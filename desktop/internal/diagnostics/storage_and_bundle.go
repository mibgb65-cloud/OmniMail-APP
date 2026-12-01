package diagnostics

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
	"omnimail/internal/security"
)

type StorageBreakdown struct {
	ProfileDir          string `json:"profileDir"`
	DatabaseBytes       int64  `json:"databaseBytes"`
	RawMessagesBytes    int64  `json:"rawMessagesBytes"`
	AttachmentsBytes    int64  `json:"attachmentsBytes"`
	LogsAndExportsBytes int64  `json:"logsAndExportsBytes"`
	TotalUsedBytes      int64  `json:"totalUsedBytes"`
	DiskFreeBytes       int64  `json:"diskFreeBytes"`
}

var (
	reHopFrom = regexp.MustCompile(`(?i)\bfrom\s+([^\s;()]+)`)
	reHopBy   = regexp.MustCompile(`(?i)\bby\s+([^\s;()]+)`)
	reHopTLS  = regexp.MustCompile(`(?i)\b(TLSv1\.[0-3][^\s;()]*)`)
)

func GetMessageRawSource(sess *profilemgr.Session, mailID string) (RawSourceView, error) {
	var rawSHA, rawHeaders, bodyText string
	err := sess.DB.QueryRow(`SELECT raw_blob_sha256, raw_headers, body_text FROM messages WHERE id = ?`,
		strings.TrimSpace(mailID)).Scan(&rawSHA, &rawHeaders, &bodyText)
	if err != nil {
		return RawSourceView{}, apperr.New(apperr.CodeNotFound, "未找到该邮件记录")
	}

	var rawBytes []byte
	if rawSHA != "" && sess.Blobs != nil {
		rawBytes, _ = sess.Blobs.GetRawEML(rawSHA)
	}
	if len(rawBytes) == 0 {
		rawBytes = []byte(rawHeaders + "\r\n\r\n" + bodyText)
	}
	total := int64(len(rawBytes))
	truncated := false
	const maxView = 2 * 1024 * 1024
	viewText := string(rawBytes)
	if len(rawBytes) > maxView {
		truncated = true
		viewText = string(rawBytes[:maxView]) + "\n\n[--- 源码超过 2 MB，后续大附件 Base64 已截断，请导出 .eml 查看完整文件 ---]"
	}

	spf, dkim, dmarc := security.ParseAuthResults(rawHeaders)
	return RawSourceView{
		MailID:     mailID,
		SPF:        spf,
		DKIM:       dkim,
		DMARC:      dmarc,
		Hops:       parseReceivedHops(rawHeaders),
		RawHeaders: rawHeaders,
		RawSource:  viewText,
		Truncated:  truncated,
		TotalBytes: total,
	}, nil
}

func parseReceivedHops(rawHeaders string) []ReceivedHop {
	unfolded := strings.ReplaceAll(strings.ReplaceAll(rawHeaders, "\r\n ", " "), "\n ", " ")
	unfolded = strings.ReplaceAll(strings.ReplaceAll(unfolded, "\r\n\t", " "), "\n\t", " ")
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(unfolded, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(l)), "received:") {
			lines = append(lines, strings.TrimSpace(l[9:]))
		}
	}
	// Received 头按倒序压栈，反转后展示从发端到收端的真实路由顺序
	hops := make([]ReceivedHop, 0, len(lines))
	for i := len(lines) - 1; i >= 0; i-- {
		raw := lines[i]
		hop := ReceivedHop{Index: len(hops) + 1, RawLine: raw}
		if m := reHopFrom.FindStringSubmatch(raw); len(m) == 2 {
			hop.FromHost = m[1]
		}
		if m := reHopBy.FindStringSubmatch(raw); len(m) == 2 {
			hop.ByHost = m[1]
		}
		if m := reHopTLS.FindStringSubmatch(raw); len(m) == 2 {
			hop.TLSInfo = m[1]
		}
		hops = append(hops, hop)
	}
	return hops
}

func GetStorageBreakdown(sess *profilemgr.Session) StorageBreakdown {
	pDir := sess.ProfileDir
	dbBytes := fileSize(filepath.Join(pDir, "mail.db")) +
		fileSize(filepath.Join(pDir, "mail.db-wal")) +
		fileSize(filepath.Join(pDir, "mail.db-shm"))
	rawBytes := dirSize(filepath.Join(pDir, "blobs", "raw"))
	attBytes := dirSize(filepath.Join(pDir, "blobs", "attachments"))
	otherBytes := dirSize(filepath.Join(pDir, "logs")) + dirSize(filepath.Join(pDir, "exports"))
	free := queryFreeDiskBytes(pDir)
	return StorageBreakdown{
		ProfileDir:          pDir,
		DatabaseBytes:       dbBytes,
		RawMessagesBytes:    rawBytes,
		AttachmentsBytes:    attBytes,
		LogsAndExportsBytes: otherBytes,
		TotalUsedBytes:      dbBytes + rawBytes + attBytes + otherBytes,
		DiskFreeBytes:       free,
	}
}

func ClearAttachmentCache(sess *profilemgr.Session) (int64, error) {
	attDir := filepath.Join(sess.ProfileDir, "blobs", "attachments")
	freed := dirSize(attDir)
	_ = os.RemoveAll(attDir)
	_ = os.MkdirAll(attDir, 0o700)
	_, _ = sess.DB.Exec(`
		UPDATE attachments SET status='remote', blob_sha256='', local_path=''
		WHERE is_inline = 0 AND status = 'ready'
	`)
	_, _ = sess.DB.Exec(`PRAGMA optimize`)
	return freed, nil
}
