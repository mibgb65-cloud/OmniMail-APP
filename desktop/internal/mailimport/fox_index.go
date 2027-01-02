package mailimport

import (
	"context"
	"slices"
	"strings"

	"omnimail/internal/mailimport/clients"
	"omnimail/internal/mailimport/content"
	"omnimail/internal/mailimport/foxindex"
	"omnimail/internal/mailproto"
)

type foxReader struct {
	connected bool
	hints     *foxindex.FolderHints
	source    *clients.FoxIndex
	store     *foxindex.Store
	pending   map[string]foxCandidate
}

func (r *foxReader) close() {
	if r.store != nil {
		r.store.Close()
	}
}

// 优先使用完整原件。普通邮件文件不可读时，才尝试同一账户中已验证的文本和信封。
func (r *foxReader) read(ctx context.Context, f DiscoveredFile, work *rawWorkItem) {
	if f.FoxIndex == nil || f.FoxID == 0 {
		return
	}
	if r.source != f.FoxIndex {
		r.close()
		r.source = f.FoxIndex
		r.store, _ = foxindex.Open(ctx, r.source)
		if r.store != nil {
			r.store.MatchFolders(ctx, r.source, r.hints)
		}
	}
	if r.store == nil {
		return
	}
	if work.readErr == nil && r.useCache(f, work) {
		return
	}
	work.parsed, work.preParsed = nil, false
	msg, err := r.store.Read(f.FoxID)
	if err != nil {
		return
	}
	work.flags.received = msg.Received
	work.flags.known, work.flags.read = true, !msg.Unread
	work.subdir = msg.Label
	work.readErr = nil
	// 已有正文但丢失排版时，仅在能按原目录版本和 UID 直接定位的情况下取回原件。
	rich := r.connected && msg.HasHTML && msg.Validity != 0 && msg.UID != 0
	if r.pending != nil && (len(msg.Raw) == 0 || msg.ExpectedParts > 0 || rich) {
		r.remember(f, msg)
	}
	if len(msg.Raw) == 0 {
		work.missingID = msg.MessageID
		return
	}
	work.raw = msg.Raw
	work.flags.textOnly = true
	work.flags.incomplete = msg.HasAttachments
}

// 部分缓存带有合法的邮件头，但只保存了正文或附件的前半段。损坏的分段不能作为
// 已保存的附件参与指纹核对。若没有可用内容，优先回到本机文字副本。
func (r *foxReader) useCache(f DiscoveredFile, work *rawWorkItem) bool {
	msg, err := r.store.Details(f.FoxID)
	if err != nil {
		return true
	}
	parsed := work.parsed
	if !work.preParsed {
		parsed, err = mailproto.ParseRawMessage(work.raw)
	}
	work.preParsed = false
	if err != nil || parsed == nil || !strings.EqualFold(parsed.RFCMessageID, msg.MessageID) {
		work.parsed = nil
		return true
	}
	work.flags.received = msg.Received
	work.flags.known, work.flags.read = true, !msg.Unread
	work.subdir = msg.Label
	before := len(parsed.Attachments)
	parsed.Attachments = slices.DeleteFunc(parsed.Attachments, func(a mailproto.ParsedAttachment) bool {
		return a.Truncated || len(a.Data) == 0
	})
	damaged := len(parsed.Attachments) != before
	complete := !damaged && content.CompleteParts(parsed, 0)
	if !complete && len(parsed.Attachments) == 0 && (strings.TrimSpace(parsed.BodyText) == "" || parsed.MIMEIncomplete && !damaged) {
		work.raw, work.readErr = nil, errFoxCache
		return false
	}
	work.parsed = parsed
	if !complete || len(parsed.Attachments) < msg.ExpectedParts {
		work.flags.incomplete = true
		if r.pending != nil {
			msg.Raw = work.raw
			msg.ExpectedParts = max(1, msg.ExpectedParts)
			r.remember(f, msg)
		}
	}
	return true
}
