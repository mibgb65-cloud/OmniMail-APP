package mailimport

import (
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/profilemgr"
)

type clientTarget struct {
	id, email, archive string
	connectedIMAP      bool
}

// 在启动前用同一份账户快照核对所有来源。连接邮箱成功时，界面上的账户列表可能还未刷新。
func clientTargets(sess *profilemgr.Session, catalog *clients.Catalog, selections []ClientSelection) (map[string]clientTarget, error) {
	selected := make(map[string]ClientSelection, len(selections))
	for _, row := range selections {
		row.AccountID = strings.TrimSpace(row.AccountID)
		if len(catalog.Files[row.SourceID]) == 0 || selected[row.SourceID].AccountID != "" || row.AccountID == "" {
			return nil, apperr.New(apperr.CodeInvalidInput, "请检查邮件来源与目标邮箱，每份来源只能选择一次")
		}
		selected[row.SourceID] = row
	}
	rows, err := sess.DB.QueryContext(sess.Ctx, `SELECT id,email,protocol='imap' AND status IN ('connected','syncing') FROM accounts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	targetsByID := make(map[string]clientTarget)
	byEmail := make(map[string]string)
	for rows.Next() {
		var id, email string
		var imap bool
		if err := rows.Scan(&id, &email, &imap); err != nil {
			return nil, err
		}
		email = strings.ToLower(strings.TrimSpace(email))
		targetsByID[id] = clientTarget{id: id, email: email, connectedIMAP: imap}
		if _, exists := byEmail[email]; exists {
			byEmail[email] = ""
		} else if email != "" {
			byEmail[email] = id
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	targets := make(map[string]clientTarget, len(selected))
	for _, source := range catalog.Preview.Sources {
		row, ok := selected[source.ID]
		if !ok {
			continue
		}
		id := row.AccountID
		if row.Automatic {
			match := byEmail[source.Email]
			if id != source.ArchiveID && id != match {
				return nil, stalePreview()
			}
			if match != "" {
				id = match
			}
		}
		if id == source.ArchiveID {
			targets[source.ID] = clientTarget{id: id, email: source.Email, archive: source.ArchiveName}
		} else if target, exists := targetsByID[id]; exists {
			targets[source.ID] = target
		} else {
			return nil, apperr.New(apperr.CodeInvalidInput, "目标邮箱不可用，请重新选择")
		}
	}
	if len(targets) != len(selected) {
		return nil, stalePreview()
	}
	return targets, nil
}
