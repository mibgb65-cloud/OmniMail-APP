package syncer

import (
	"encoding/json"
	"errors"

	"omnimail/internal/jmap"
)

type jmapQueuedOp struct {
	id                 int64
	remoteID, sourceID string
	kind, target       string
}

func (s *jmapSync) queuedOps() ([]jmapQueuedOp, error) {
	rows, err := s.db().QueryContext(s.ctx, `SELECT id,remote_msg_id,remote_mailbox,op_type,target_folder
		FROM imap_op_queue WHERE account_id=? AND remote_msg_id<>'' ORDER BY id LIMIT ?`, s.acc.ID, s.cli.SetLimit())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []jmapQueuedOp
	for rows.Next() {
		var op jmapQueuedOp
		if err := rows.Scan(&op.id, &op.remoteID, &op.sourceID, &op.kind, &op.target); err != nil {
			return nil, err
		}
		out = append(out, op)
	}
	return out, rows.Err()
}

// flushQueue 只确认已在本地生效的离线操作，确认队列项不算邮件变更。
func (s *jmapSync) flushQueue() (confirmed int64, err error) {
	for {
		ops, err := s.queuedOps()
		if err != nil || len(ops) == 0 {
			return confirmed, err
		}
		n, err := s.flushOps(ops)
		confirmed += n
		if err != nil {
			return confirmed, err
		}
	}
}

func (s *jmapSync) flushOps(ops []jmapQueuedOp) (int64, error) {
	updates := make(map[string]map[string]any)
	destroyed := make(map[string]bool)
	sent := make([]jmapQueuedOp, 0, len(ops))
	moves := make(map[string]jmapQueuedOp)
	for _, op := range ops {
		switch op.kind {
		case "delete_perm":
			destroyed[op.remoteID] = true
		case "move":
			if s.targetMailbox(op.target) == "" {
				continue
			}
			moves[op.remoteID] = op
		case "mark_read", "mark_unread", "star", "unstar":
			patch := patchFor(updates, op.remoteID)
			keyword := "$seen"
			if op.kind == "star" || op.kind == "unstar" {
				keyword = "$flagged"
			}
			var value any
			if op.kind == "mark_read" || op.kind == "star" {
				value = true
			}
			patch[jmap.PatchKey("keywords", keyword)] = value
		default:
			continue
		}
		sent = append(sent, op)
	}
	var destroy []string
	for id := range destroyed {
		delete(updates, id)
		delete(moves, id)
		destroy = append(destroy, id)
	}
	if err := s.patchMoves(updates, moves); err != nil {
		return 0, err
	}
	if len(updates)+len(destroy) == 0 {
		return 0, errors.New("JMAP 离线操作等待有效的目标文件夹")
	}
	result, err := s.cli.SetEmails(s.ctx, updates, destroy)
	if err != nil {
		return 0, err
	}
	confirmed := make([]int64, 0, len(sent))
	for _, op := range sent {
		if result.Succeeded(op.remoteID, destroyed[op.remoteID]) {
			confirmed = append(confirmed, op.id)
		}
	}
	raw, _ := json.Marshal(confirmed)
	res, err := s.db().ExecContext(s.ctx, `DELETE FROM imap_op_queue WHERE account_id=? AND id IN (SELECT value FROM json_each(?))`,
		s.acc.ID, string(raw))
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if len(confirmed) < len(ops) {
		return n, errors.New("部分 JMAP 离线操作未被服务器接受，已保留待重试")
	}
	return n, err
}

func (s *jmapSync) patchMoves(updates map[string]map[string]any, moves map[string]jmapQueuedOp) error {
	if len(moves) == 0 {
		return nil
	}
	ids := make([]string, 0, len(moves))
	for id := range moves {
		ids = append(ids, id)
	}
	current, err := s.cli.GetEmails(s.ctx, ids, false)
	if err != nil {
		return err
	}
	for _, item := range current.List {
		move := moves[item.ID]
		primary := move.sourceID
		if !item.MailboxIDs[primary] {
			primary, _ = s.selectMailbox(item.MailboxIDs)
		}
		target := s.targetMailbox(move.target)
		patch := patchFor(updates, item.ID)
		patch[jmap.PatchKey("mailboxIds", target)] = true
		if primary != "" && primary != target {
			patch[jmap.PatchKey("mailboxIds", primary)] = nil
		}
	}
	for _, id := range current.NotFound {
		// 幂等 no-op 仍通过 Email/set 收到明确的 notFound 回执。
		patchFor(updates, id)[jmap.PatchKey("mailboxIds", s.targetMailbox(moves[id].target))] = true
	}
	return nil
}

func patchFor(updates map[string]map[string]any, id string) map[string]any {
	if updates[id] == nil {
		updates[id] = make(map[string]any)
	}
	return updates[id]
}
