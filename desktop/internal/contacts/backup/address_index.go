package backup

import (
	"context"
	"database/sql"
	"strings"
)

// addressKey 使用完整字符串的小写形式作为地址身份，保留 NUL 等全部字符，
// 避免 SQLite NOCASE 在 NUL 处截断导致等长前缀不同的历史地址被误判相等。
func addressKey(address string) string {
	return strings.ToLower(address)
}

type localAddresses struct {
	contacts map[string]string
	aliases  map[string]string
}

func loadLocalAddresses(ctx context.Context, tx *sql.Tx) (*localAddresses, error) {
	idx := &localAddresses{contacts: map[string]string{}, aliases: map[string]string{}}
	rows, err := tx.QueryContext(ctx, `SELECT id, email FROM contacts ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, email string
		if err := rows.Scan(&id, &email); err != nil {
			rows.Close()
			return nil, err
		}
		key := addressKey(email)
		if _, ok := idx.contacts[key]; !ok {
			idx.contacts[key] = id
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	aliasRows, err := tx.QueryContext(ctx, `SELECT email, contact_id FROM contact_aliases ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	for aliasRows.Next() {
		var email, contactID string
		if err := aliasRows.Scan(&email, &contactID); err != nil {
			aliasRows.Close()
			return nil, err
		}
		key := addressKey(email)
		if _, ok := idx.aliases[key]; !ok {
			idx.aliases[key] = contactID
		}
	}
	if err := aliasRows.Err(); err != nil {
		aliasRows.Close()
		return nil, err
	}
	aliasRows.Close()
	return idx, nil
}

func (idx *localAddresses) find(address string) (string, bool) {
	key := addressKey(address)
	if id, ok := idx.contacts[key]; ok {
		return id, true
	}
	if id, ok := idx.aliases[key]; ok {
		return id, true
	}
	return "", false
}

func (idx *localAddresses) addContact(email, id string) {
	idx.contacts[addressKey(email)] = id
}

func (idx *localAddresses) addAlias(email, id string) {
	idx.aliases[addressKey(email)] = id
}

func loadContactIDs(tx *sql.Tx) (map[string]string, error) {
	rows, err := tx.Query(`SELECT id, email FROM contacts ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := map[string]string{}
	for rows.Next() {
		var id, email string
		if err := rows.Scan(&id, &email); err != nil {
			return nil, err
		}
		key := addressKey(email)
		if _, ok := ids[key]; !ok {
			ids[key] = id
		}
	}
	return ids, rows.Err()
}
