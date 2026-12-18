package mcpbridge

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"omnimail/internal/mcpserver"
)

func HasSavedConnection(id string) bool {
	dir, err := root(id)
	if err != nil {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, "secrets.vault"))
	return err == nil && info.Mode().IsRegular()
}

// 重新导入沿用原连接，密钥只在本地服务内使用。
func Prepare(db *sql.DB, profile, id, token string, port int) (Launch, error) {
	if _, err := root(id); err != nil {
		return Launch{}, err
	}
	if token == "" {
		if !HasSavedConnection(id) {
			return Launch{}, errors.New("此连接没有本机授权记录，请重新接入")
		}
		link, err := loadConnection(id)
		if err != nil {
			return Launch{}, err
		}
		token = link.Token
	}
	if _, err := mcpserver.ValidatePluginKey(db, id, token, profile); err != nil {
		return Launch{}, err
	}
	return Save(id, token, port)
}
