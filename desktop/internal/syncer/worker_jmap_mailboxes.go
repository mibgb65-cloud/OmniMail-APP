package syncer

import (
	"encoding/json"
	"sort"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
)

func (s *jmapSync) saveMailboxes(mailboxes []jmap.Mailbox) error {
	tx, err := s.db().BeginTx(s.ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	s.boxes = make(map[string]jmap.Mailbox, len(mailboxes))
	ids := make([]string, 0, len(mailboxes))
	for _, mb := range mailboxes {
		if mb.ID == "" {
			return apperr.New(apperr.CodeConnFailed, "JMAP 邮箱文件夹缺少标识")
		}
		s.boxes[mb.ID] = mb
		ids = append(ids, mb.ID)
		folder := mailproto.FolderForJMAPRole(mb.Role, mb.Name)
		_, err := tx.ExecContext(s.ctx, `INSERT INTO remote_mailboxes
			(id,account_id,remote_name,local_folder,remote_id,remote_role,total_count,unread_count,history_exhausted,updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET remote_name=excluded.remote_name,
			local_folder=excluded.local_folder,remote_role=excluded.remote_role,total_count=excluded.total_count,
			unread_count=excluded.unread_count,updated_at=excluded.updated_at,
			history_exhausted=CASE WHEN excluded.total_count=0 THEN 1 WHEN excluded.total_count>remote_mailboxes.total_count
			THEN 0 ELSE remote_mailboxes.history_exhausted END`,
			s.localMailboxID(mb.ID), s.acc.ID, mb.Name, folder, mb.ID, mb.Role, max(mb.TotalEmails, 0),
			max(mb.Unread, 0), mb.TotalEmails == 0, time.Now().UnixMilli())
		if err != nil {
			return err
		}
	}
	raw, _ := json.Marshal(ids)
	if _, err := tx.ExecContext(s.ctx, `DELETE FROM remote_mailboxes WHERE account_id=? AND remote_id<>''
		AND remote_id NOT IN (SELECT value FROM json_each(?))`, s.acc.ID, string(raw)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *jmapSync) localMailboxID(remoteID string) string {
	if remoteID == "" {
		return ""
	}
	return s.acc.ID + ":" + remoteID
}

func (s *jmapSync) selectMailbox(ids map[string]bool) (string, string) {
	// 本地只显示一个主文件夹；保留服务端的多文件夹关系，由回写逻辑只移除当前来源。
	var id, folder string
	best := 1000
	for candidate, present := range ids {
		mb, ok := s.boxes[candidate]
		if !present || !ok {
			continue
		}
		f := mailproto.FolderForJMAPRole(mb.Role, mb.Name)
		rank := folderPriority(f)
		if f == "trash" || f == "spam" {
			rank -= 100
		}
		if rank < best || (rank == best && candidate < id) {
			id, folder, best = candidate, f, rank
		}
	}
	if folder == "" {
		folder = "custom"
	}
	return id, folder
}

func (s *jmapSync) targetMailbox(folder string) string {
	ids := make([]string, 0, len(s.boxes))
	for id := range s.boxes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		mb := s.boxes[id]
		if mb.Role != "" && mailproto.FolderForJMAPRole(mb.Role, "") == folder {
			return id
		}
	}
	for _, id := range ids {
		mb := s.boxes[id]
		if folder == s.localMailboxID(id) || folder == id || mailproto.FolderForJMAPRole(mb.Role, mb.Name) == folder {
			return id
		}
	}
	return ""
}
