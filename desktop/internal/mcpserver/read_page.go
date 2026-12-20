package mcpserver

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
)

type readPageInput struct {
	Cursor   string `json:"cursor"`
	PageSize int    `json:"pageSize"`
}

func (p readPageInput) resolve(source string) (int64, int, error) {
	size := p.PageSize
	if size == 0 {
		size = 50
	}
	if size < 1 || size > 100 {
		return 0, 0, apperr.New(apperr.CodeInvalidInput, "单页数量应为 1~100，可继续翻页读取")
	}
	if p.Cursor == "" {
		return 0, size, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(p.Cursor)
	prefix := "v1:" + source + ":"
	if err != nil || !strings.HasPrefix(string(decoded), prefix) {
		return 0, 0, apperr.New(apperr.CodeInvalidInput, "分页游标与当前资料不匹配")
	}
	after, err := strconv.ParseInt(strings.TrimPrefix(string(decoded), prefix), 10, 64)
	if err != nil || after < 0 {
		return 0, 0, apperr.New(apperr.CodeInvalidInput, "分页游标无效")
	}
	return after, size, nil
}

func encodeReadCursor(source string, after int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte("v1:" + source + ":" + strconv.FormatInt(after, 10)))
}

// SQL 标识符只由业务目录常量提供，外部输入仅作为绑定参数。
func readRowsPage(ctx context.Context, db *sql.DB, source, from, fields, where string, args []any, input readPageInput) (map[string]any, error) {
	after, size, err := input.resolve(source)
	if err != nil {
		return nil, err
	}
	query := "SELECT r.rowid," + fields + " FROM " + from + " WHERE (" + where + ") AND r.rowid>? ORDER BY r.rowid LIMIT ?"
	params := append(append([]any{}, args...), after, size+1)
	rows, err := db.QueryContext(ctx, query, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, size)
	lastRowID := after
	hasMore := false
	for rows.Next() {
		values := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		if len(items) == size {
			hasMore = true
			break
		}
		lastRowID, _ = values[0].(int64)
		item := map[string]any{}
		for i := 1; i < len(columns); i++ {
			name, value := columns[i], values[i]
			if raw, ok := value.([]byte); ok {
				value = string(raw)
			}
			if strings.HasSuffix(name, "Json") {
				if raw, ok := value.(string); ok {
					var decoded any
					if json.Unmarshal([]byte(raw), &decoded) == nil {
						value = decoded
					}
				}
				name = strings.TrimSuffix(name, "Json")
			}
			item[name] = value
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	cursor := ""
	if hasMore {
		cursor = encodeReadCursor(source, lastRowID)
	}
	return map[string]any{"items": items, "count": len(items), "hasMore": hasMore, "nextCursor": cursor}, nil
}
