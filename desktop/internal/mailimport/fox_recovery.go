package mailimport

import (
	"context"
	"time"

	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/content"
	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

// 先保留离线导入结果。网络请求在写事务外执行，取消或断网后已保存的内容仍可用。
func (r *foxReader) recover(ctx context.Context, snap *JobSnapshot, deps RunDeps, index *dedupIndex, labels *labelResolver, opts prepareOptions) {
	if len(r.pending) == 0 || r.store == nil || deps.openOriginals == nil || deps.missing == nil {
		return
	}
	items := r.candidates(ctx, snap, deps, index)
	if len(items) == 0 || !r.connected {
		return
	}
	refs := make([]syncer.ImportLookup, len(items))
	for i := range items {
		refs[i] = items[i].lookup
	}
	snap.RecoveryTotal = len(items)
	defer func() {
		snap.recoveryInterrupted = ctx.Err() == nil && (snap.recoveryInterrupted || snap.RecoveryDone < snap.RecoveryTotal)
		snap.RecoveryDone, snap.RecoveryTotal = 0, 0
	}()
	emitProgress(deps.OnProgress, *snap)
	reader := deps.openOriginals(ctx, snap.AccountID, deps.AccountEmail)
	if reader == nil {
		return
	}
	defer reader.Close()
	var lastEmit time.Time
	var added []string
	var foundFolder bool
	reader.Read(ctx, refs, func(i int, original *syncer.ImportOriginal) {
		if ctx.Err() != nil {
			return
		}
		item := items[i]
		if original != nil {
			msg := item.prepare(ctx, r, original, deps, index, opts)
			if ctx.Err() != nil {
				return
			}
			if item.save(msg, snap, deps, index, labels) {
				if item.existing == "" {
					added = append(added, msg.msgID)
				}
				foundFolder = foundFolder || msg.path != "" && importpath.Role(msg.path) == ""
			}
		}
		snap.RecoveryDone++
		if time.Since(lastEmit) >= 200*time.Millisecond {
			emitProgress(deps.OnProgress, *snap)
			lastEmit = time.Now()
		}
	})
	if foundFolder && ctx.Err() == nil && r.restoreFolders(ctx, snap, deps, index) != nil {
		snap.recoveryInterrupted = true
	}
	if len(added) > 0 && deps.OnBatchImported != nil {
		deps.OnBatchImported(snap.AccountID, added)
	}
}

// 只有正文、附件和线上位置都写入成功后，才从缺失数量中扣除这封邮件。
func (item foxCandidate) save(msg preparedMessage, snap *JobSnapshot, deps RunDeps, index *dedupIndex, labels *labelResolver) bool {
	if msg.err != nil {
		snap.recoveryInterrupted = true
		return false
	}
	if msg.msgID == "" {
		return false
	}
	res, err := commitPreparedBatch(context.Background(), deps.DB, snap, true, []preparedMessage{msg}, index, labels, "")
	if err != nil || len(res.failures) > 0 {
		snap.recoveryInterrupted = true
		return false
	}
	if len(res.importedIDs)+res.updated != 1 {
		return false
	}
	item.recordRecovery(snap, deps.missing, len(res.importedIDs) == 1)
	return true
}

func (item foxCandidate) prepare(ctx context.Context, r *foxReader, original *syncer.ImportOriginal, deps RunDeps, index *dedupIndex, opts prepareOptions) preparedMessage {
	p, err := mailproto.ParseCompleteMessage(original.Raw)
	if err != nil || p == nil || item.lookup.FormatOnly && p.BodyHTML == "" || len(mailproto.ExtractRawHeaderValues(p.RawHeaders, "From")) != 1 {
		return preparedMessage{}
	}
	dates := mailproto.ExtractRawHeaderValues(p.RawHeaders, "Date")
	if len(dates) != 1 {
		return preparedMessage{}
	}
	p.SentAt, err = parseTolerantMailDate(dates[0])
	if err != nil || !r.store.MatchesOriginal(item.localID, p) {
		return preparedMessage{}
	}
	state, err := r.store.State(item.localID)
	if err != nil {
		return preparedMessage{}
	}
	if path := original.FolderPath(); path != "" {
		item.lookup.Path = path
	}
	// 在净化排版和准备附件前核对旧正文，避免持有写锁解析 HTML。
	var previousSHA string
	if item.existing != "" {
		var text string
		err = deps.DB.QueryRowContext(ctx, "SELECT raw_blob_sha256,body_text FROM messages WHERE account_id=? AND id=?", opts.accountID, item.existing).Scan(&previousSHA, &text)
		if err != nil {
			return preparedMessage{err: err}
		}
		if previousSHA == "" || !content.MatchesText(text, p.BodyText, p.BodyHTML) {
			return preparedMessage{}
		}
	}
	opts.completeCopy, opts.parsed = true, p
	msg := prepareRawMessage(deps.Blobs, index, opts, "Foxmail", original.Raw, state.Received, item.lookup.Path)
	msg.flags = localFlags{known: true, read: !state.Unread}
	msg.recvMs = state.Received.UnixMilli()
	msg.path, msg.original = item.lookup.Path, original
	msg.restoreID, msg.restoreSHA = item.existing, previousSHA
	return msg
}

func (item foxCandidate) recordRecovery(snap *JobSnapshot, missing *missingCopies, inserted bool) {
	snap.RecoveredCount++
	key := normalizeRFCKey(item.lookup.MessageID)
	if inserted {
		snap.ImportedCount++
		if copy, ok := missing.source[key]; ok && copy.row == missing.current {
			snap.MissingBodyCount--
			delete(missing.source, key)
		} else if snap.SkippedDuplicate > 0 {
			snap.SkippedDuplicate--
		}
		return
	}
	if !missing.complete(snap, key) {
		snap.UpdatedCount++
		if snap.SkippedDuplicate > 0 {
			snap.SkippedDuplicate--
		}
	}
}
