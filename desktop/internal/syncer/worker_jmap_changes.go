package syncer

import (
	"errors"
	"slices"
	"time"

	"omnimail/internal/jmap"
)

var jmapRecentFirst = []map[string]any{{"property": "receivedAt", "isAscending": false}}

func (s *jmapSync) align(mailboxState string) error {
	// 在分页前记录 Email state；期间发生的新变动由下一次增量补齐。
	snapshot, err := s.cli.GetEmails(s.ctx, nil, false)
	if err != nil {
		return err
	}
	known, err := s.knownIDs()
	if err != nil {
		return err
	}
	window := s.acc.OfflineWindowDays
	if window < 0 {
		window = 90
	}
	filter := map[string]any{}
	maxAlign := 0
	if window > 0 {
		after := time.Now().UTC().AddDate(0, 0, -window).Truncate(time.Second)
		filter["after"] = after.Format(time.RFC3339)
	} else {
		// 全量模式下首屏对齐仅先拉最新一批，避免阻塞首屏，剩余由后台全量调度器续拉。
		maxAlign = maxInitialPerBox
	}
	var state string
	for pos := 0; ; {
		limit := jmapPageSize
		if maxAlign > 0 && maxAlign-pos < limit {
			limit = maxAlign - pos
		}
		if maxAlign > 0 && limit <= 0 {
			break
		}
		page, err := s.cli.QueryAndGetEmails(s.ctx, filter, jmapRecentFirst, pos, limit)
		if err != nil {
			return err
		}
		if (state != "" && state != page.QueryState) || (len(page.IDs) > 0 && page.Position != pos) {
			return errors.New("JMAP 邮箱在分页期间变化，正在等待重新对齐")
		}
		state = page.QueryState
		if len(page.IDs) == 0 {
			break
		}
		if err := s.applyPage(jmap.ChangePage{Created: page.EmailList, Updated: page.EmailList}, IngestSourceInitial); err != nil {
			return err
		}
		pos += len(page.IDs)
	}
	// 旧邮件可能由历史回填入库，不在当前离线窗口里。逐批核对而非误删整批。
	for ids := range slices.Chunk(known, 200) {
		items, err := s.cli.GetEmails(s.ctx, ids, false)
		if err != nil {
			return err
		}
		if err := s.applyPage(jmap.ChangePage{Updated: items, Email: jmap.Changes{Destroyed: items.NotFound}}); err != nil {
			return err
		}
	}
	return s.saveStates(snapshot.State, mailboxState)
}

func (s *jmapSync) knownIDs() ([]string, error) {
	rows, err := s.db().QueryContext(s.ctx, `SELECT remote_msg_id FROM messages WHERE account_id=? AND remote_msg_id<>''`, s.acc.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *jmapSync) applyPage(page jmap.ChangePage, sources ...IngestSource) error {
	source := IngestSourceIncremental
	if len(sources) > 0 {
		source = sources[0]
	}
	for _, e := range page.Created.List {
		if err := s.ingest(e, source); err != nil {
			return err
		}
	}
	if len(page.Updated.List)+len(page.Email.Destroyed) == 0 {
		return nil
	}
	tx, err := s.db().BeginTx(s.ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	updatedBefore, removedBefore := len(s.delta.UpdatedIDs), len(s.delta.RemovedIDs)
	committed := false
	defer func() {
		if !committed {
			s.delta.UpdatedIDs = s.delta.UpdatedIDs[:updatedBefore]
			s.delta.RemovedIDs = s.delta.RemovedIDs[:removedBefore]
		}
	}()
	for _, e := range page.Updated.List {
		if _, err := s.updateKnown(tx, e); err != nil {
			return err
		}
	}
	for _, id := range page.Email.Destroyed {
		if err := s.removeKnown(tx, id); err != nil {
			return err
		}
	}
	err = tx.Commit()
	committed = err == nil
	return err
}
