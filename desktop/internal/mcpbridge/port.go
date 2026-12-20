package mcpbridge

import (
	"encoding/json"
	"errors"
	"omnimail/internal/config"
	"omnimail/internal/security"
	"os"
	"path/filepath"
	"sync"
)

var linksMu sync.Mutex

// 端口记录和密钥保存在同一份受保护的连接中，只更新现存的授权。
func SyncPort(id string, port int) error {
	if err := config.ValidateMcpPort(port); err != nil {
		return err
	}
	dir, err := root(id)
	if err != nil {
		return err
	}
	if _, err = os.Stat(filepath.Join(dir, "secrets.vault")); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	linksMu.Lock()
	defer linksMu.Unlock()
	link, err := loadConnection(id)
	if err != nil {
		return err
	}
	if link.Port == port {
		return nil
	}
	return persist(dir, id, connection{Port: port, Token: link.Token})
}

func persist(dir, id string, link connection) error {
	v, err := security.OpenVault(id, dir)
	if err != nil {
		return err
	}
	data, err := json.Marshal(link)
	if err != nil {
		return err
	}
	return v.SetProtected("mcp", string(data))
}
