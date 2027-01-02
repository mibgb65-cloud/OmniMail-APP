package mailimport

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/mailimport/content"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/security"
	"omnimail/internal/storage"
	"omnimail/internal/syncer"
)

type preparedAttachment struct {
	id, partID, fn, ext, mime, cid, kind, status, sha, path, prev string
	inlineInt                                                     int
	size                                                          int64
}

type preparedMessage struct {
	original              *syncer.ImportOriginal
	restoreID, restoreSHA string
	path                  string
	flags                 localFlags
	pst                   *pstSource
	sourceLabel           string
	msgID                 string
	rfcClean              string
	inReplyTo             string
	refsJSON              string
	toJSON                string
	ccJSON                string
	bccJSON               string
	parsed                *mailproto.ParsedEmail
	snippet               string
	sanitized             string
	rawSHA                string
	sentMs                int64
	recvMs                int64
	sizeBytes             int64
	hasRemoteImg          bool
	securityJSON          string
	meetingJSON           string
	digest                mailsignal.Digest
	attachments           []preparedAttachment
	attNames              []string
	labelNames            []string
	isDuplicate           bool
	err                   error
}

type prepareOptions struct {
	parsed           *mailproto.ParsedEmail
	completeCopy     bool
	keepFolders      bool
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
		// 即使原件相同，复导的 Foxmail 文字副本也可能从其他客户端补回目录名。
		if opts.keepFolders && (!opts.completeCopy || len(dedup.legacy) > 0) {
			header := mailproto.ExtractRawHeaderBlock(raw[:min(len(raw), 65536)])
			if ids := mailproto.ExtractRawHeaderValues(header, "Message-ID"); len(ids) == 1 {
				res.rfcClean = mailproto.ArchiveMessageID(ids[0])
			}
		}
		res.rawSHA = rawSHA
		res.isDuplicate = true
		return res
	}

	parsed := opts.parsed
	var err error
	if parsed == nil {
		parsed, err = mailproto.ParseRawMessage(raw)
	}
	if err != nil || parsed == nil {
		if err == nil {
			err = fmt.Errorf("无法解析邮件结构")
		}
		res.err = err
		return res
	}

	rfcClean := strings.Trim(strings.TrimSpace(parsed.RFCMessageID), "<>")
	if dedup.HasRFC(rfcClean) && !dedup.needsContent(opts, rfcClean, len(parsed.Attachments)) {
		res.rfcClean = rfcClean
		if opts.keepFolders {
			parsed.Attachments = nil
			parsed.BodyHTML = ""
			res.parsed = parsed
		}
		res.rawSHA = rawSHA
		res.isDuplicate = true
		return res
	}

	if blobs != nil {
		storedSHA, putErr := blobs.PutRawEML(raw)
		if putErr != nil {
			res.err = fmt.Errorf("保存邮件原件失败")
			return res
		}
		if storedSHA != "" {
			rawSHA = storedSHA
		}
	}

	msgID := deriveImportMsgID(opts.accountID, rfcClean, rawSHA)
	attRows, attNames, cidMap, err := prepareImportAttachments(blobs, msgID, parsed.BodyHTML, parsed.Attachments)
	if err != nil {
		res.err = err
		return res
	}
	sanitizedHTML, hasRemoteImg := security.SanitizeMailHTML(parsed.BodyHTML, cidMap)
	if sanitizedHTML == "" && parsed.BodyText != "" {
		sanitizedHTML = security.PlainTextToHTML(parsed.BodyText)
	}
	snippet := mailproto.MakeSnippet(parsed.BodyText, parsed.BodyHTML, 140)
	recvMs, sentMs := resolveImportTimestamps(parsed, fallbackModTime)
	digest := mailsignal.ComputeDigest(parsed.Sender.Email, snippet, parsed.RawHeaders, parsed.BodyText, sanitizedHTML)

	secJSON := ""
	if opts.phishingEnabled && opts.targetFolder != "sent" && opts.targetFolder != "drafts" {
		secJSON = content.SecurityJSON(parsed)
	}
	meetingJSON := content.MeetingJSON(parsed, opts.accountEmail)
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
