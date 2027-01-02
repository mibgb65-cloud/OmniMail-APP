package mailimport

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/storage"
)

type batchCommitResult struct {
	copies              []savedCopy
	textOnly, updated   int
	importedIDs         []string
	skipped, incomplete int
	failures            []FailedItem
}

func commitPreparedBatch(
	ctx context.Context,
	db txStarter,
	snap *JobSnapshot,
	markAsRead bool,
	batch []preparedMessage,
	dedup *dedupIndex,
	labels *labelResolver,
	archiveName string,
) (batchCommitResult, error) {
	accountID := snap.AccountID
	tree := &mailfolders.ImportTree{Account: accountID, Job: snap.JobID}
	var out batchCommitResult
	if len(batch) == 0 {
		return out, nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if mailfolders.IsCustom(snap.TargetFolder) {
		if err = mailfolders.CheckImportTarget(tx, accountID, snap.TargetFolder); err != nil {
			return out, err
		}
	}
	if err := dedup.refresh(tx, accountID); err != nil {
		return out, err
	}

	nowMs := time.Now().UnixMilli()
	unreadInt := 1
	if markAsRead {
		unreadInt = 0
	}
	touchedThreads := make(map[string]struct{})
	searchItems := make([]preparedMessage, 0, len(batch))
	stagedRFC, stagedSHA := make(map[string]bool), make(map[string]bool)

	for _, item := range batch {
		if item.err != nil {
			out.failures = append(out.failures, FailedItem{Source: item.sourceLabel, Reason: apperr.MessageOf(item.err, "解析或保存邮件失败")})
			continue
		}
		if archiveName != "" {
			if err := accounts.EnsureImportArchive(tx, accountID, archiveName); err != nil {
				return out, err
			}
			archiveName = ""
		}
		tree.Job = snap.JobID
		if snap.UploadRequested && item.pst == nil {
			tree.Job += "/local"
		}
		if item.isDuplicate || dedup.HasRFC(item.rfcClean) || dedup.HasSHA(item.rawSHA) || stagedRFC[normalizeRFCKey(item.rfcClean)] || stagedSHA[item.rawSHA] {
			updated, err := item.matchExisting(tx, tree, snap, dedup)
			if err != nil {
				return out, err
			}
			if updated {
				out.updated++
				out.noteQuality(item)
			} else {
				out.skipped++
			}
			continue
		}
		target, err := item.destination(tx, tree, snap.TargetFolder)
		if err != nil {
			return out, err
		}
		unread := unreadInt
		if item.flags.known && !item.flags.read {
			unread = 1
		}
		if p := item.pst; p != nil {
			if p.folder {
				continue
			}
			if p.read {
				unread = 0
			}
		}
		// 单封保存失败时同步撤销新建的会话，后续来源可以继续重试该邮件。
		if _, err = tx.Exec("SAVEPOINT import_message"); err != nil {
			return out, err
		}
		tid, err := resolveImportedThread(tx, accountID, item, dedup.threadLookup())
		if err == nil {
			err = insertImportedRow(tx, accountID, tid, target, unread, item)
		}
		if err != nil {
			if _, undo := tx.Exec("ROLLBACK TO import_message; RELEASE import_message"); undo != nil {
				return out, undo
			}
			out.failures = append(out.failures, FailedItem{Source: item.sourceLabel, Reason: "保存邮件失败"})
			continue
		}
		if _, err = tx.Exec("RELEASE import_message"); err != nil {
			return out, err
		}
		if err = item.record(tx, tree.Job, target); err != nil {
			return out, err
		}
		if dedup != nil && dedup.enabled {
			dedup.rememberThread(item.rfcClean, tid)
			stagedRFC[normalizeRFCKey(item.rfcClean)] = item.rfcClean != ""
			stagedSHA[item.rawSHA] = item.rawSHA != ""
		}
		labelIDs := labels.ResolveIDsInTx(tx, item.labelNames)
		if err := insertImportedAux(tx, item, labelIDs, nowMs); err != nil {
			return out, err
		}
		if err := storage.SaveChatDigest(tx, item.msgID, item.digest.IsAutomated, item.digest.ChatPreview, item.digest.RichLayout, mailsignal.DigestVersion); err != nil {
			return out, err
		}
		searchItems = append(searchItems, item)
		touchedThreads[tid] = struct{}{}
		out.importedIDs = append(out.importedIDs, item.msgID)
		out.noteQuality(item)
	}

	if len(out.failures) == len(batch) {
		return out, nil // 全部失败时随事务回滚自动创建的空归档。
	}
	if err := insertImportedSearch(tx, searchItems); err != nil {
		return out, err
	}
	for tid := range touchedThreads {
		if err := mailproto.RefreshThreadStats(tx, tid); err != nil {
			return out, err
		}
	}
	if err := tx.Commit(); err != nil {
		return out, err
	}
	dedup.recordCopies(out.copies)
	return out, nil
}

func resolveImportedThread(tx *sql.Tx, accountID string, item preparedMessage, threads map[string]string) (string, error) {
	participants := make([]string, 0, len(item.parsed.To)+len(item.parsed.Cc))
	for _, a := range item.parsed.To {
		participants = append(participants, a.Email)
	}
	for _, a := range item.parsed.Cc {
		participants = append(participants, a.Email)
	}
	return mailproto.ResolveOrCreateThread(tx, mailproto.ThreadMatchInput{
		AccountID:    accountID,
		RFCMessageID: item.rfcClean,
		InReplyTo:    item.inReplyTo,
		References:   item.parsed.References,
		Subject:      item.parsed.Subject,
		SenderEmail:  item.parsed.Sender.Email,
		Participants: participants,
		ReceivedAtMs: item.recvMs,
		ThreadByRFC:  threads,
	}, item.snippet)
}
