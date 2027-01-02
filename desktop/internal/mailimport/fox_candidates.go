package mailimport

import (
	"context"
	"slices"
	"strings"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/mailimport/foxindex"
	"omnimail/internal/syncer"
)

// 等同一邮箱的本机副本全部入库再决定是否联网。仅暂存定位信息，避免积压原件和附件。
type foxCandidate struct {
	lookup   syncer.ImportLookup
	source   *clients.FoxIndex
	localID  uint32
	missing  bool
	existing string
}

func (r *foxReader) remember(f DiscoveredFile, msg foxindex.Message) {
	key := normalizeRFCKey(msg.MessageID)
	item := foxCandidate{
		lookup: syncer.ImportLookup{
			MessageID: msg.MessageID, Path: importpath.Clean(msg.Label),
			UID: msg.UID, Validity: msg.Validity, FormatOnly: len(msg.Raw) > 0 && msg.ExpectedParts == 0,
		},
		source: f.FoxIndex, localID: f.FoxID, missing: len(msg.Raw) == 0,
	}
	old, exists := r.pending[key]
	if !exists {
		r.pending[key] = item
		return
	}
	// 优先使用能核对正文和附件的记录。原位置失效时，另一个文件夹里的副本仍可用。
	preferNew := !item.missing && (old.missing || old.lookup.FormatOnly && !item.lookup.FormatOnly)
	if !preferNew {
		item, old = old, item
	}
	if old.source == item.source && old.lookup.MessageID == item.lookup.MessageID && r.store.SameEnvelope(old.localID, item.localID) {
		item.addLocation(old.lookup)
	}
	r.pending[key] = item
}

func (item *foxCandidate) addLocation(other syncer.ImportLookup) {
	// 限制异常索引对单封邮件触发的额外查询数。
	for _, pos := range append(other.Alternates, syncer.ImportLocation{UID: other.UID, Validity: other.Validity}) {
		if pos.UID == 0 || pos.Validity == 0 || pos.UID == item.lookup.UID && pos.Validity == item.lookup.Validity {
			continue
		}
		if len(item.lookup.Alternates) < 8 && !slices.Contains(item.lookup.Alternates, pos) {
			item.lookup.Alternates = append(item.lookup.Alternates, pos)
		}
	}
}

func (r *foxReader) candidates(ctx context.Context, snap *JobSnapshot, deps RunDeps, index *dedupIndex) []foxCandidate {
	var result []foxCandidate
	for key, item := range r.pending {
		if ctx.Err() != nil {
			return nil
		}
		if item.source != r.source || strings.HasSuffix(key, "@omnimail.invalid") {
			continue
		}
		if index.HasRFC(key) {
			if !index.needsContent(prepareOptions{completeCopy: true}, key, 0) || !item.needsOriginal(ctx, deps, snap) {
				continue
			}
		} else if !item.missing {
			continue
		}
		if path := deps.missing.folder(key); path != "" && (item.lookup.Path == "INBOX" || importpath.Role(path) == "") {
			item.lookup.Path = path
		}
		result = append(result, item)
	}
	// 缺正文的邮件优先处理。同一邮件在多个目录中出现时，只核对一次。
	slices.SortFunc(result, func(a, b foxCandidate) int {
		if a.missing != b.missing {
			if a.missing {
				return -1
			}
			return 1
		}
		if a.lookup.FormatOnly != b.lookup.FormatOnly {
			if a.lookup.FormatOnly {
				return 1
			}
			return -1
		}
		return strings.Compare(a.lookup.MessageID, b.lookup.MessageID)
	})
	return result
}

func (item *foxCandidate) needsOriginal(ctx context.Context, deps RunDeps, snap *JobSnapshot) bool {
	var incomplete bool
	var previousSHA string
	err := deps.DB.QueryRowContext(ctx, `SELECT min(m.id),p.incomplete,m.raw_blob_sha256
 FROM messages m INDEXED BY idx_msg_rfc_id JOIN pst_messages p ON p.message_id=m.id
 WHERE m.account_id=? AND m.rfc_message_id=? AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id=''
 AND (p.text_only OR p.incomplete) AND p.pending_box='' HAVING count(*)=1`, snap.AccountID, item.lookup.MessageID).
		Scan(&item.existing, &incomplete, &previousSHA)
	if err != nil {
		return false
	}
	key := normalizeRFCKey(item.lookup.MessageID)
	// 复导时，即使已保存的文字副本被判为重复，仍要报告尚未补齐的附件。
	if _, counted := deps.missing.partial[key]; incomplete && !counted {
		deps.missing.partial[key] = reportedQuality{priorSHA: previousSHA, row: deps.missing.current, incomplete: true, duplicate: true}
		snap.IncompleteCount++
	}
	return true
}
