package mailimport

import (
	"context"
	"database/sql"
)

// 同一账户的来源共用一个任务编号。按实际写入的来源记录未补齐的内容，
// 后续来源拿到原件时，只扣减这封邮件在原来源中的提示数量。
type reportedQuality struct {
	priorSHA                        string
	row                             int
	textOnly, incomplete, duplicate bool
}

type savedCopy struct {
	key, sha             string
	textOnly, incomplete bool
}

func (out *batchCommitResult) noteQuality(item preparedMessage) {
	if item.flags.textOnly {
		out.textOnly++
	}
	if item.flags.incomplete {
		out.incomplete++
	}
	out.copies = append(out.copies, savedCopy{
		key: normalizeRFCKey(item.rfcClean), sha: item.rawSHA, textOnly: item.flags.textOnly, incomplete: item.flags.incomplete,
	})
}

func (p *missingCopies) track(snap *JobSnapshot, copies []savedCopy) {
	if p == nil {
		return
	}
	for _, copy := range copies {
		if copy.key == "" {
			continue
		}
		p.complete(snap, copy.key)
		if copy.textOnly || copy.incomplete {
			p.partial[copy.key] = reportedQuality{row: p.current, textOnly: copy.textOnly, incomplete: copy.incomplete}
		}
	}
}

func (p *missingCopies) complete(snap *JobSnapshot, key string) bool {
	old, counted := p.partial[key]
	if !counted {
		return false
	}
	delete(p.partial, key)
	if old.row != p.current {
		p.corrected = append(p.corrected, old)
		return false
	}
	if old.textOnly {
		snap.TextOnlyCount--
	}
	if old.incomplete {
		snap.IncompleteCount--
	}
	return !old.duplicate
}

func (p *missingCopies) applyCorrections(job *JobSnapshot) {
	for _, prev := range p.corrected {
		row := &job.Sources[prev.row]
		if prev.textOnly {
			row.TextOnly--
			job.TextOnlyCount--
		}
		if prev.incomplete {
			row.Incomplete--
			job.IncompleteCount--
		}
	}
	p.corrected = nil
}

// 在批次提交后再发布判重结果。若写入原件或关联线上位置失败，后续来源仍可重试。
func (d *dedupIndex) recordCopies(copies []savedCopy) {
	if d == nil || !d.enabled || len(copies) == 0 {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, c := range copies {
		d.add(c.key, c.sha)
		if c.key != "" && (c.textOnly || c.incomplete) {
			d.partial[c.key] = true
		} else {
			delete(d.partial, c.key)
		}
	}
}

// 一个不完整的副本可能同时出现在 Foxmail 和其他客户端中。若复导时原文指纹一致，
// 仍在原来源下显示未补齐的附件。后续成功补齐的副本已从 partial 移除。
func (p *missingCopies) rememberDuplicate(ctx context.Context, db *sql.DB, account string, item preparedMessage) {
	if p == nil || !item.isDuplicate || item.rawSHA == "" || item.flags.textOnly || !item.flags.incomplete {
		return
	}
	sha := item.rawSHA
	// 重建 MIME 时分隔符会变化。这种副本需核对原有正文和信封，再取已保存的指纹。
	if item.parsed != nil {
		kind, _ := item.origin()
		err := db.QueryRowContext(ctx, `SELECT min(m.raw_blob_sha256) FROM messages m INDEXED BY idx_msg_rfc_id
 JOIN pst_messages p ON p.message_id=m.id WHERE m.account_id=? AND m.rfc_message_id=? AND p.kind=?
 AND p.incomplete AND NOT p.text_only AND m.sender_email=? COLLATE NOCASE AND m.sent_at/1000=?
 AND m.subject=? AND m.body_text=? HAVING count(*)=1`, account, item.rfcClean, kind, item.parsed.Sender.Email, item.parsed.SentAt.Unix(), item.parsed.Subject, item.parsed.BodyText).Scan(&sha)
		if err != nil || sha == "" {
			return
		}
	}
	if p.prior == nil {
		p.prior = map[string]int{}
	}
	if _, seen := p.prior[sha]; !seen {
		p.prior[sha] = p.current
	}
}

func (p *missingCopies) attributeDuplicates(job *JobSnapshot) {
	if len(p.prior) == 0 {
		return
	}
	for _, q := range p.partial {
		if source, ok := p.prior[q.priorSHA]; ok && source != q.row && q.incomplete {
			job.Sources[q.row].Incomplete--
			job.Sources[source].Incomplete++
		}
	}
}
