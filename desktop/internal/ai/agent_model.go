package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/eino-contrib/jsonschema"

	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

// 工具轮次只接受完整响应，避免把中途断开的参数当成可执行请求。
type AgentTool struct {
	Name        string
	Description string
	Parameters  *jsonschema.Schema
}

type AgentCall struct {
	ID           string
	NativeID     string `json:",omitempty"`
	Name         string
	Args         json.RawMessage
	Signature    string `json:",omitempty"`
	Result       string `json:",omitempty"`
	Rejection    string `json:",omitempty"`
	RejectedTool string `json:",omitempty"`
}

type AgentResponse struct {
	Text   string
	Calls  []AgentCall
	Tokens int
	// 部分兼容服务要求在同轮工具回填时带回此字段。仅在本次请求链的内存中使用。
	ReasoningContent *string `json:"-"`
}

type AgentImage struct {
	MimeType string
	Data     string
}

type AgentRequest struct {
	System, User string
	Images       []AgentImage
	Effort       string
	Rounds       []AgentResponse
	Tools        []AgentTool
	OnText       func(string) error
}

var ErrAgentProtocol = errors.New("模型返回的内容不完整或格式有误，请重试")
var ErrUnsupportedTools = errors.New("当前服务未接受工具请求")
var ErrUnsupportedStream = errors.New("当前服务不支持流式回复")

func validateAgentImages(images []AgentImage) error {
	if len(images) > 4 {
		return ErrAgentProtocol
	}
	for _, image := range images {
		switch image.MimeType {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
		default:
			return ErrAgentProtocol
		}
		if len(image.Data) == 0 || len(image.Data) > 8<<20 {
			return ErrAgentProtocol
		}
		if _, err := base64.StdEncoding.DecodeString(image.Data); err != nil {
			return ErrAgentProtocol
		}
	}
	return nil
}

func AgentProvider(sess *profilemgr.Session, s config.AppSettings) (ProviderConfig, error) {
	if !s.AiEnabled {
		return ProviderConfig{}, errors.New("请先在设置中开启 AI 助手")
	}
	cfg, err := NormalizeProviderConfig(resolveProviderConfig(sess, s), true)
	if err != nil {
		return cfg, err
	}
	return cfg, requireProviderKey(cfg)
}

func AgentStep(ctx context.Context, cfg ProviderConfig, input AgentRequest) (AgentResponse, error) {
	cfg, err := NormalizeProviderConfig(cfg, true)
	if err != nil {
		return AgentResponse{}, err
	}
	if err = requireProviderKey(cfg); err != nil {
		return AgentResponse{}, err
	}
	if err = validateAgentImages(input.Images); err != nil {
		return AgentResponse{}, err
	}
	var endpoint string
	var payload agentObject
	var parse func([]byte) (AgentResponse, error)
	switch cfg.Provider {
	case "claude":
		endpoint, payload, parse = cfg.BaseURL+"/messages", claudeAgentBody(cfg.Model, input), parseClaudeAgent
	case "gemini":
		endpoint = cfg.BaseURL + "/models/" + url.PathEscape(cfg.Model) + ":generateContent"
		payload, parse = geminiAgentBody(input), parseGeminiAgent
	default:
		endpoint, payload, parse = cfg.BaseURL+"/chat/completions", openAgentBody(cfg.Model, input), parseOpenAgent
	}
	if err = setAgentEffort(cfg.Provider, input.Effort, payload); err != nil {
		return AgentResponse{}, err
	}
	if input.OnText != nil {
		if cfg.Provider == "gemini" {
			endpoint = strings.TrimSuffix(endpoint, ":generateContent") + ":streamGenerateContent?alt=sse"
		} else {
			payload["stream"] = true
		}
	}
	raw, err := json.Marshal(payload)
	limit := 1 << 20
	if len(input.Images) > 0 {
		limit = 24 << 20
	}
	if err != nil || len(raw) > limit {
		return AgentResponse{}, ErrAgentProtocol
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return AgentResponse{}, mapNetworkError(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if input.OnText != nil {
		req.Header.Set("Accept", "text/event-stream, application/json")
	}
	switch cfg.Provider {
	case "claude":
		req.Header.Set("anthropic-version", "2023-06-01")
		req.Header.Set("x-api-key", cfg.APIKey)
	case "gemini":
		req.Header.Set("x-goog-api-key", cfg.APIKey)
	default:
		if cfg.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		}
	}
	resp, err := providerHTTPClient(45 * time.Second).Do(req)
	if err != nil {
		return AgentResponse{}, mapNetworkError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity {
			if unsupported := rejectedAgentOption(data, input); unsupported != nil {
				return AgentResponse{}, unsupported
			}
		}
		return AgentResponse{}, mapHTTPStatusError(resp.StatusCode, string(data))
	}
	result, err := readAgentResponse(ctx, resp.Body, cfg.Provider, input.OnText, parse)
	if err != nil {
		return AgentResponse{}, err
	}
	if len(result.Calls) > 0 && len(input.Tools) == 0 || !config.ValidAiText(result.Text, 32000) || len(result.Calls) == 0 && strings.TrimSpace(result.Text) == "" {
		return AgentResponse{}, ErrAgentProtocol
	}
	seen := map[string]bool{}
	for _, c := range result.Calls {
		if c.ID == "" || seen[c.ID] || len(c.ID) > 256 || !config.ValidAiText(c.ID, 256) || c.Name == "" || !config.ValidAiText(c.Name, 80) || len(c.Signature) > 128*1024 || len(c.Args) > 32000 || !json.Valid(c.Args) || !strings.HasPrefix(strings.TrimSpace(string(c.Args)), "{") {
			return AgentResponse{}, ErrAgentProtocol
		}
		seen[c.ID] = true
	}
	return result, nil
}
