package mailimport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

type preparedAttachment struct {
	id, partID, fn, ext, mime, cid, kind, status, sha, path, prev string
	inlineInt                                                     int
	size                                                          int64
}

type preparedMessage struct {
	pst          *pstSource
	sourceLabel  string
	msgID        string
	rfcClean     string
	inReplyTo    string
	refsJSON     string
	toJSON       string
	ccJSON       string
	bccJSON      string
	parsed       *mailproto.ParsedEmail
	snippet      string
	sanitized    string
	rawSHA       string
	sentMs       int64
	recvMs       int64
	sizeBytes    int64
	hasRemoteImg bool
	securityJSON string
	meetingJSON  string
	digest       mailsignal.Digest
	attachments  []preparedAttachment
	attNames     []string
	labelNames   []string
	isDuplicate  bool
	err          error
}

type prepareOptions struct {
	accountID        string
	accountEmail     string
	phishingEnabled  bool
	targetFolder     string
	baseLabels       []string
	mapSubdirToLabel bool
}

func prepareRawMessage(
	blobs *storage.BlobStore,
	dedup *dedupIndex,
	opts prepareOptions,
	sourceLabel string,
	raw []byte,
	fallbackModTime time.Time,
	subdir string,
) preparedMessage {
	res := preparedMessage{sourceLabel: sourceLabel}
	if len(raw) == 0 {
		res.err = fmt.Errorf("邮件内容为空")
		return res
	}
	if int64(len(raw)) > MaxSingleMessageBytes {
		res.err = errMBOXMessageTooLarge
		return res
	}

	sum := sha256.Sum256(raw)
	rawSHA := hex.EncodeToString(sum[:])
	if dedup.HasSHA(rawSHA) {
		res.rawSHA = rawSHA
		res.isDuplicate = true
		return res
	}

	parsed, err := mailproto.ParseRawMessage(raw)
	if err != nil || parsed == nil {
		if err == nil {
			err = fmt.Errorf("无法解析邮件结构")
		}
		res.err = err
		return res
	}

	rfcClean := strings.Trim(strings.TrimSpace(parsed.RFCMessageID), "<>")
	if dedup.HasRFC(rfcClean) {
		res.rfcClean = rfcClean
		res.rawSHA = rawSHA
		res.isDuplicate = true
		return res
	}

	if blobs != nil {
		storedSHA, putErr := blobs.PutRawEML(raw)
		if putErr != nil {
			res.err = fmt.Errorf("归档原始邮件失败: %w", putErr)
			return res
		}
		if storedSHA != "" {
			rawSHA = storedSHA
		}
	}

	msgID := deriveImportMsgID(opts.accountID, rfcClean, rawSHA)
	attRows, attNames, cidMap := prepareImportAttachments(blobs, msgID, parsed.BodyHTML, parsed.Attachments)
	sanitizedHTML, hasRemoteImg := security.SanitizeMailHTML(parsed.BodyHTML, cidMap)
	if sanitizedHTML == "" && parsed.BodyText != "" {
		sanitizedHTML = security.PlainTextToHTML(parsed.BodyText)
	}
	snippet := mailproto.MakeSnippet(parsed.BodyText, parsed.BodyHTML, 140)
	recvMs, sentMs := resolveImportTimestamps(parsed, fallbackModTime)
	digest := mailsignal.ComputeDigest(parsed.Sender.Email, snippet, parsed.RawHeaders, parsed.BodyText, sanitizedHTML)

	secJSON := ""
	if opts.phishingEnabled && opts.targetFolder != "sent" && opts.targetFolder != "drafts" {
		secJSON = evaluateImportSecurity(parsed)
	}
	meetingJSON := parseImportMeetingJSON(parsed, opts.accountEmail)
	// 原件和附件已归档，后续批量写库只需要正文、净化后的 HTML 和附件元数据。
	parsed.Attachments = nil
	parsed.BodyHTML = ""
	parsed.RawICS = ""

	toJ, _ := json.Marshal(parsed.To)
	ccJ, _ := json.Marshal(parsed.Cc)
	bccJ, _ := json.Marshal(parsed.Bcc)
	refsJ, _ := json.Marshal(parsed.References)

	labels := make([]string, 0, len(opts.baseLabels)+1)
	labels = append(labels, opts.baseLabels...)
	if opts.mapSubdirToLabel && subdir != "" {
		labels = append(labels, subdir)
	}

	res.msgID = msgID
	res.rfcClean = rfcClean
	res.inReplyTo = strings.Trim(strings.TrimSpace(parsed.InReplyTo), "<>")
	res.refsJSON = string(refsJ)
	res.toJSON = string(toJ)
	res.ccJSON = string(ccJ)
	res.bccJSON = string(bccJ)
	res.parsed = parsed
	res.snippet = snippet
	res.sanitized = sanitizedHTML
	res.rawSHA = rawSHA
	res.sentMs = sentMs
	res.recvMs = recvMs
	res.sizeBytes = int64(len(raw))
	res.hasRemoteImg = hasRemoteImg
	res.securityJSON = secJSON
	res.meetingJSON = meetingJSON
	res.digest = digest
	res.attachments = attRows
	res.attNames = attNames
	res.labelNames = labels
	return res
}
