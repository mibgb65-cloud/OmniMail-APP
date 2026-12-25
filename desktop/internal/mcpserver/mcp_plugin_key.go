package mcpserver

import (
	"crypto/subtle"
	"database/sql"
	"errors"
)

// 本地导入校验不更新客户端实际连接时间。
func ValidatePluginKey(db *sql.DB, id, token, profile string) (ClientKeyDTO, error) {
	var empty ClientKeyDTO
	denied := errors.New("当前工作空间的 MCP 授权已失效，请重新创建")
	if prof, ok := ParseTokenProfileID(token); !ok || prof != profile {
		return empty, denied
	}
	row := db.QueryRow(`SELECT `+clientColumns+` FROM mcp_clients WHERE id=? AND revoked_at IS NULL AND transport=?`, id, TransportMCP)
	client, hash, ok := scanClientRow(row)
	if !ok || subtle.ConstantTimeCompare([]byte(hash), []byte(HashToken(token))) != 1 {
		return empty, denied
	}
	return client, nil
}
