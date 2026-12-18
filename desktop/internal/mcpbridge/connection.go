package mcpbridge

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"

	"omnimail/internal/config"
	"omnimail/internal/security"
)

const Flag = "--omnimail-mcp-stdio"

var validID = regexp.MustCompile(`^mcpcli-[0-9]+-[0-9a-f]{10}$`)

type connection struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

type Launch struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func root(id string) (string, error) {
	if !validID.MatchString(id) {
		return "", errors.New("无效的本地连接标识")
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "OmniMail", "integrations", id), nil
}

func Save(id, token string, port int) (Launch, error) {
	dir, err := root(id)
	if err != nil {
		return Launch{}, err
	}
	if err := config.ValidateMcpPort(port); err != nil {
		return Launch{}, err
	}
	exe, err := os.Executable()
	if err != nil {
		return Launch{}, err
	}
	if !security.OSVaultProtectionAvailable() {
		return Launch{}, errors.New("系统凭据保护不可用，请使用手动配置")
	}
	linksMu.Lock()
	defer linksMu.Unlock()
	if err := persist(dir, id, connection{Port: port, Token: token}); err != nil {
		return Launch{}, err
	}
	return Launch{Command: exe, Args: []string{Flag, id}}, nil
}

func Forget(id string) error {
	linksMu.Lock()
	defer linksMu.Unlock()
	dir, err := root(id)
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dir, "secrets.vault"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func loadConnection(id string) (connection, error) {
	var link connection
	dir, err := root(id)
	if err != nil {
		return link, err
	}
	v, err := security.OpenVault(id, dir)
	if err != nil {
		return link, err
	}
	value, ok := v.Get("mcp")
	if !ok || json.Unmarshal([]byte(value), &link) != nil || link.Token == "" || config.ValidateMcpPort(link.Port) != nil {
		return link, errors.New("请在 OmniMail 中重新导入此连接")
	}
	return link, nil
}
