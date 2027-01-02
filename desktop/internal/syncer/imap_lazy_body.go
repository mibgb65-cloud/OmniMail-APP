package syncer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
)

const imapPartPrefix = "imap-part:"

type imapBody struct {
	*imapclient.FetchMessageBuffer
	raw    []byte
	parsed *mailproto.ParsedEmail
}

func fetchMailboxBodies(cli *imapclient.Client, db *sql.DB, acc accounts.EmailAccountDTO, mb mailproto.DiscoveredMailbox,
	ids []imap.UID, opts syncMailboxOptions) ([]imapBody, *imapclient.Client, error) {
	opts.batch = opts.download.begin(mb.LocalFolder, len(ids))
	if len(ids) == 1 && opts.sizes[ids[0]] >= lazyMessageSize {
		msg, metrics, err := fetchByPart(cli, ids[0], opts)
		if cancel := imapContextErr(opts.Ctx); cancel != nil {
			return nil, cli, cancel
		}
		if msg.parsed != nil && !needsImportOriginal(db, acc.ID, mb.LocalFolder, msg.parsed, opts.sizes[ids[0]]) {
			opts.batch.complete(ids[0])
			AppendSyncLog(db, opts.ProfileDir, acc.ID, "IMAP", "info", "message-fetch", metrics.duration.Milliseconds(),
				fmt.Sprintf("UID=%d 已下载正文，附件按需下载", ids[0]), metrics.String())
			return []imapBody{msg}, cli, nil
		}
		if metrics.duration > 0 && errors.Is(err, context.DeadlineExceeded) {
			_, next, confirmErr := confirmTimedOutBody(cli, db, acc.ID, mb, ids[0], &imap.FetchItemBodySection{Peek: true}, opts, metrics, err)
			return nil, next, confirmErr
		}
		// 服务器不支持分段读取时改取原件。断开后先核实同一文件夹的 UIDVALIDITY。
		if isConnectionLevelError(err) {
			if opts.Reconnect == nil {
				return nil, cli, err
			}
			cli, _, err = opts.reconnectMailbox(cli, mb.RemoteName)
			if err != nil {
				return nil, cli, err
			}
		}
	}
	section := &imap.FetchItemBodySection{Peek: true}
	msgs, cli, err := fetchBatchWithFallback(cli, db, acc, mb, ids, section, opts)
	bodies := make([]imapBody, 0, len(msgs))
	for _, msg := range msgs {
		if raw := msg.FindBodySection(section); len(raw) > 0 {
			bodies = append(bodies, imapBody{FetchMessageBuffer: msg, raw: raw})
		}
	}
	return bodies, cli, err
}

type imapPartPlan struct {
	header, content *imap.FetchItemBodySection
	remote          string
	size            int64
}

func planParts(structure imap.BodyStructure) []imapPartPlan {
	if _, ok := structure.(*imap.BodyStructureMultiPart); !ok {
		return nil
	}
	var plans []imapPartPlan
	var deferred, invalid bool
	structure.Walk(func(path []int, node imap.BodyStructure) bool {
		if len(plans) >= 64 || len(path) > 16 {
			invalid = true
			return false
		}
		leaf, ok := node.(*imap.BodyStructureSinglePart)
		if !ok {
			switch node.MediaType() {
			case "multipart/mixed", "multipart/alternative", "multipart/related":
				return true
			default:
				invalid = true
				return false
			}
		}
		path = slices.Clone(path)
		plan := imapPartPlan{header: &imap.FetchItemBodySection{Part: path, Specifier: imap.PartSpecifierMIME, Peek: true}, size: int64(leaf.Size)}
		disposition := leaf.Disposition()
		attachment := disposition != nil && strings.EqualFold(disposition.Value, "attachment")
		if disposition == nil && leaf.Filename() != "" && !strings.EqualFold(leaf.Type, "text") {
			attachment = true
		}
		_, kind := mailproto.ClassifyAttachmentKind(leaf.Filename(), leaf.MediaType())
		if attachment && leaf.ID == "" && kind != "ics" && leaf.MediaType() != "text/calendar" && leaf.Size > 0 {
			deferred = true
			var nums []string
			for _, n := range path {
				nums = append(nums, strconv.Itoa(n))
			}
			plan.remote = imapPartPrefix + strings.Join(nums, ".")
			if strings.EqualFold(leaf.Encoding, "base64") {
				plan.size = plan.size * 3 / 4
			}
		} else {
			plan.content = &imap.FetchItemBodySection{Part: path, Peek: true}
		}
		plans = append(plans, plan)
		return true
	})
	if !deferred || invalid {
		return nil
	}
	return plans
}

func fetchByPart(cli *imapclient.Client, uid imap.UID, opts syncMailboxOptions) (imapBody, transferMetrics, error) {
	var result imapBody
	var metrics transferMetrics
	ids := []imap.UID{uid}
	meta, err := runIMAPWithTimeout(opts.Ctx, cli, imapControlCmdTimeout, "读取邮件结构", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(buildCompactUIDSet(ids), &imap.FetchOptions{UID: true, BodyStructure: &imap.FetchItemBodyStructure{Extended: true}}).Collect()
	})
	if err != nil || len(meta) != 1 || meta[0].UID != uid {
		return result, metrics, err
	}
	plans := planParts(meta[0].BodyStructure)
	if len(plans) == 0 {
		return result, metrics, nil
	}
	header := &imap.FetchItemBodySection{Specifier: imap.PartSpecifierHeader, Peek: true}
	sections := []*imap.FetchItemBodySection{header}
	for _, plan := range plans {
		sections = append(sections, plan.header)
		if plan.content != nil {
			sections = append(sections, plan.content)
		}
	}
	msgs, metrics, err := fetchSections(opts.Ctx, cli, ids, sections, opts.sizes[uid], opts.bodyFetchTimeout(ids), opts.batch)
	if err != nil || len(msgs) != 1 {
		return result, metrics, err
	}
	msg := msgs[0]
	top := msg.FindBodySection(header)
	if len(top) == 0 {
		return result, metrics, nil
	}
	var parts []mailproto.IMAPPart
	for _, plan := range plans {
		part := mailproto.IMAPPart{Header: msg.FindBodySection(plan.header), RemoteID: plan.remote, Size: plan.size}
		if len(part.Header) == 0 {
			return result, metrics, nil
		}
		if plan.content != nil {
			part.Body = msg.FindBodySection(plan.content)
			if part.Body == nil || int64(len(part.Body)) < plan.size {
				return result, metrics, nil
			}
		}
		parts = append(parts, part)
	}
	parsed, err := mailproto.ParseIMAPParts(top, parts)
	if err != nil {
		return result, metrics, err
	}
	return imapBody{FetchMessageBuffer: msg, parsed: parsed}, metrics, nil
}
