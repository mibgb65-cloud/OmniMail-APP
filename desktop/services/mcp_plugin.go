package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"omnimail/internal/agentharness"
	"omnimail/internal/config"
	"omnimail/internal/mcpbridge"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

type McpPluginResult struct {
	Name   string `json:"name"`
	Target string `json:"target"`
	Config string `json:"config"`
}

// 快速导入使用当前工作空间签发的本机 MCP 授权。地址由活动空间确定，调用者不能指定命令和转发目标。
func (s *McpService) ImportPlugin(ctx context.Context, clientID, token, target string) (McpPluginResult, error) {
	var empty McpPluginResult
	if target != "codex" && target != "claude_code" && target != "generic" {
		return empty, errors.New("不支持的客户端")
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return empty, err
	}
	launch, err := s.preparePlugin(sess, clientID, token)
	if err != nil {
		return empty, err
	}
	name := "omnimail-" + clientID[strings.LastIndexByte(clientID, '-')+1:]
	packed, err := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{name: launch}}, "", "  ")
	if err != nil {
		return empty, err
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	stop := context.AfterFunc(sess.Ctx, cancel)
	defer stop()
	switch target {
	case "codex":
		dir, plugin, err := mcpbridge.WritePlugin(clientID, launch)
		if err != nil {
			return empty, err
		}
		if err = agentharness.InstallCodexPlugin(ctx, dir, plugin); err != nil {
			return empty, err
		}
	case "claude_code":
		payload, err := json.Marshal(launch)
		if err != nil {
			return empty, err
		}
		if err = agentharness.InstallClaudeMCP(ctx, name, payload); err != nil {
			return empty, err
		}
	}
	if sess.Ctx.Err() != nil || !mcpbridge.HasSavedConnection(clientID) {
		return empty, errors.New("工作空间已切换或授权已撤销")
	}
	return McpPluginResult{Name: name, Target: target, Config: string(packed)}, nil
}

// 凭据写入与端口修改、撤销串行。调用 CLI 时允许用户随时撤销授权。
func (s *McpService) preparePlugin(sess *profilemgr.Session, clientID, token string) (mcpbridge.Launch, error) {
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()
	settings := config.LoadProfileSettings(sess.ProfileDir)
	status := s.mcpMgr.GetStatus()
	if !status.Enabled || !status.Running || status.Paused || status.ActiveProfileID != sess.Meta.ID || settings.McpPort != status.Port {
		return mcpbridge.Launch{}, errors.New("请先在当前工作空间开启 MCP 服务")
	}
	if len(token) > 256 || strings.TrimSpace(token) != token {
		return mcpbridge.Launch{}, errors.New("无效的客户端密钥")
	}
	return mcpbridge.Prepare(sess.DB, sess.Meta.ID, clientID, token, status.Port)
}

func syncPluginPorts(sess *profilemgr.Session, port int) error {
	clients, err := mcpserver.ListActiveClientKeys(sess.DB)
	if err != nil {
		return err
	}
	var failure error
	for _, client := range clients {
		if client.Transport == mcpserver.TransportMCP && mcpbridge.SyncPort(client.ID, port) != nil {
			failure = errors.New("端口已保存，部分本地插件需要重新接入")
		}
	}
	return failure
}
