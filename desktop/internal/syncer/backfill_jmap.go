package syncer

import (
	"context"
	"errors"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/jmap"
	"omnimail/internal/profilemgr"
)

func backfillJMAPFolder(ctx context.Context, sess *profilemgr.Session, hooks PipelineHooks, mb backfillMailboxRow, limit int, report func(backfillStep)) error {
	acc, err := accounts.GetByID(sess.DB, sess.Vault, mb.AccountID)
	if err != nil {
		return err
	}
	client, err := accounts.OpenJMAP(ctx, sess.DB, sess.Vault, acc)
	if err != nil {
		return err
	}
	defer client.Close()
	mailboxes, err := client.DiscoverMailboxes(ctx)
	if err != nil {
		return err
	}
	s := jmapSync{ctx: ctx, w: &SyncWorker{sess: sess, hooks: hooks}, acc: acc, cli: client, boxes: make(map[string]jmap.Mailbox)}
	for _, box := range mailboxes.List {
		s.boxes[box.ID] = box
	}
	var oldest int64
	if err := sess.DB.QueryRowContext(ctx, `SELECT COALESCE(MIN(received_at),0) FROM messages WHERE remote_mailbox_id=?`, mb.ID).Scan(&oldest); err != nil {
		return err
	}
	filter := map[string]any{"inMailbox": mb.RemoteID}
	if oldest > 0 {
		// 将同一秒的边界邮件也纳入查询，由远端 ID 去重；否则同一时间到达的邮件可能被跳过。
		cutoff := time.UnixMilli(oldest).UTC().Truncate(time.Second).Add(time.Second)
		filter["before"] = cutoff.Format(time.RFC3339)
	}
	var queryState string
	var step backfillStep
	s.onCreated = func(folder string) {
		step.created++
		step.addFolder(mb.LocalFolder)
		step.addFolder(folder)
	}
	for pos := 0; len(s.delta.AddedIDs) < limit; {
		page, err := client.QueryAndGetEmails(ctx, filter, jmapRecentFirst, pos, min(jmapPageSize, limit-len(s.delta.AddedIDs)))
		if err != nil {
			return err
		}
		if (queryState != "" && queryState != page.QueryState) || (len(page.IDs) > 0 && page.Position != pos) {
			return errors.New("JMAP 邮箱在回填期间变化，请重试")
		}
		queryState = page.QueryState
		if len(page.IDs) == 0 {
			res, err := sess.DB.ExecContext(ctx, `UPDATE remote_mailboxes SET history_exhausted=1,updated_at=? WHERE id=? AND history_exhausted=0`,
				time.Now().UnixMilli(), mb.ID)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if n > 0 {
				step.advanced = true
				step.addFolder(mb.LocalFolder)
				report(step)
			}
			return err
		}
		for _, email := range page.List {
			if err := s.ingest(email, IngestSourceBackfill); err != nil {
				report(step)
				return err
			}
		}
		report(step)
		step = backfillStep{}
		pos += len(page.IDs)
	}
	return nil
}
