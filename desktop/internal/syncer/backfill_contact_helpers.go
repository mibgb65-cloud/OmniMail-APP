package syncer

import (
	"context"
	"database/sql"
	"sort"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func normalizeContactBackfillEmails(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		em := strings.ToLower(strings.TrimSpace(item))
		if len(em) < 3 || len(em) > 160 || !strings.Contains(em, "@") || strings.ContainsAny(em, "\r\n ") {
			continue
		}
		if _, ok := seen[em]; ok {
			continue
		}
		seen[em] = struct{}{}
		out = append(out, em)
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func listContactBackfillMailboxes(db *sql.DB, accountIDs []string) ([]backfillMailboxRow, error) {
	query := `
		SELECT id, account_id, remote_name, local_folder, uid_validity, oldest_uid, last_uid, total_count, remote_id
		FROM remote_mailboxes
		WHERE local_folder IN ('inbox', 'sent', 'archive') AND history_exhausted = 0`
	var args []any
	if clean := cleanNonEmptyIDs(accountIDs); len(clean) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(clean)), ",")
		query += ` AND account_id IN (` + ph + `)`
		for _, id := range clean {
			args = append(args, id)
		}
	}
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []backfillMailboxRow
	for rows.Next() {
		var r backfillMailboxRow
		if rows.Scan(&r.ID, &r.AccountID, &r.RemoteName, &r.LocalFolder, &r.UIDValidity, &r.OldestUID, &r.LastUID, &r.TotalCount, &r.RemoteID) == nil {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].AccountID != out[j].AccountID {
			return out[i].AccountID < out[j].AccountID
		}
		return folderPriority(out[i].LocalFolder) < folderPriority(out[j].LocalFolder)
	})
	return out, rows.Err()
}

func groupMailboxesByAccount(rows []backfillMailboxRow) map[string][]backfillMailboxRow {
	grouped := make(map[string][]backfillMailboxRow)
	for _, r := range rows {
		grouped[r.AccountID] = append(grouped[r.AccountID], r)
	}
	return grouped
}

func searchContactUIDsIMAP(ctx context.Context, cli *imapclient.Client, emails []string) ([]imap.UID, error) {
	seen := make(map[imap.UID]struct{})
	var firstErr error
	fields := []string{"From", "To", "Cc"}
	for _, em := range emails {
		for _, hdr := range fields {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			crit := &imap.SearchCriteria{Header: []imap.SearchCriteriaHeaderField{{Key: hdr, Value: em}}}
			data, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "CONTACT UID SEARCH "+hdr, func() (*imap.SearchData, error) {
				return cli.UIDSearch(crit, nil).Wait()
			})
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			if data != nil {
				for _, u := range data.AllUIDs() {
					if u > 0 {
						seen[u] = struct{}{}
					}
				}
			}
		}
	}
	if len(seen) == 0 && firstErr != nil {
		return nil, firstErr
	}
	out := make([]imap.UID, 0, len(seen))
	for u := range seen {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] > out[j] })
	return out, nil
}

func filterMissingLocalUIDs(db *sql.DB, mbID string, candidates []imap.UID, limit int) []imap.UID {
	if len(candidates) == 0 {
		return nil
	}
	existing := make(map[uint32]struct{})
	rows, err := db.Query(`SELECT remote_uid FROM messages WHERE remote_mailbox_id = ? AND remote_uid > 0`, mbID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var u uint32
			if rows.Scan(&u) == nil {
				existing[u] = struct{}{}
			}
		}
	}
	out := make([]imap.UID, 0, minInt(len(candidates), limit))
	for _, u := range candidates {
		if _, ok := existing[uint32(u)]; ok {
			continue
		}
		out = append(out, u)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func countIncompleteChatMailboxes(db *sql.DB, accountIDs []string) int {
	query := `
		SELECT COUNT(1) FROM remote_mailboxes rm
		WHERE rm.local_folder IN ('inbox', 'sent', 'archive')
		  AND rm.history_exhausted = 0
		  AND rm.total_count > 0`
	var args []any
	if clean := cleanNonEmptyIDs(accountIDs); len(clean) > 0 {
		ph := strings.TrimRight(strings.Repeat("?,", len(clean)), ",")
		query += ` AND rm.account_id IN (` + ph + `)`
		for _, id := range clean {
			args = append(args, id)
		}
	}
	var count int
	_ = db.QueryRow(query, args...).Scan(&count)
	return count
}

func cleanNonEmptyIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		if s := strings.TrimSpace(raw); s != "" {
			out = append(out, s)
		}
	}
	return out
}
