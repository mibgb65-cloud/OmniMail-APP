package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"omnimail/internal/ai/modelinfo"
	"omnimail/internal/apperr"
)

const (
	maxModelPages = 20
	maxModelCount = 4096
	maxModelJSON  = 2 << 20
)

type modelRow map[string]json.RawMessage

type modelsPage struct {
	Data     []modelRow `json:"data"`
	Models   []modelRow `json:"models"`
	HasMore  bool       `json:"has_more"`
	LastID   string     `json:"last_id"`
	NextPage string     `json:"nextPageToken"`
}

func FetchProviderModels(ctx context.Context, cfg ProviderConfig) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return fetchProviderModels(ctx, providerHTTPClient(15*time.Second), cfg)
}

func fetchProviderModels(ctx context.Context, client *http.Client, cfg ProviderConfig) ([]string, error) {
	catalog, err := discoverProviderModels(ctx, client, cfg)
	if err != nil {
		return nil, err
	}
	return catalog.IDs(), nil
}

func discoverProviderModels(ctx context.Context, client *http.Client, cfg ProviderConfig) (modelinfo.Catalog, error) {
	cfg, err := NormalizeProviderConfig(cfg, false)
	if err != nil {
		return nil, err
	}
	if err := requireProviderKey(cfg); err != nil {
		return nil, err
	}
	catalog := make(modelinfo.Catalog)
	cursors := make(map[string]bool)
	var cursor string
	for range maxModelPages {
		page, err := fetchModelsPage(ctx, client, cfg, cursor)
		if err != nil {
			return nil, err
		}
		var more bool
		switch cfg.Provider {
		case "gemini":
			// Gemini 可能省略空的 repeated 字段。
			for _, model := range page.Models {
				var name string
				var methods []string
				_ = json.Unmarshal(model["name"], &name)
				_ = json.Unmarshal(model["supportedGenerationMethods"], &methods)
				if id, ok := strings.CutPrefix(name, "models/"); ok && slices.Contains(methods, "generateContent") {
					addModel(catalog, id, cfg.APIKey, model)
				}
			}
			cursor, more = page.NextPage, page.NextPage != ""
		default:
			if page.Data == nil {
				return nil, apperr.New(apperr.CodeConnFailed, "服务地址未返回有效的模型列表，请检查服务地址或手动填写模型")
			}
			for _, model := range page.Data {
				var id string
				if json.Unmarshal(model["id"], &id) == nil {
					addModel(catalog, id, cfg.APIKey, model)
				}
			}
			cursor, more = page.LastID, cfg.Provider == "claude" && page.HasMore
		}
		if len(catalog) > maxModelCount {
			return nil, apperr.New(apperr.CodeConnFailed, "模型列表超出大小上限")
		}
		if !more {
			return catalog, nil
		}
		if cursor == "" || len(cursor) > 1024 || cursors[cursor] {
			return nil, apperr.New(apperr.CodeConnFailed, "模型服务返回了无效的分页信息")
		}
		cursors[cursor] = true
	}
	return nil, apperr.New(apperr.CodeConnFailed, "模型列表页数超出上限")
}

func addModel(catalog modelinfo.Catalog, id, key string, row modelRow) {
	// 不信任可配置网关或 HTTP 响应中的任意字符串。
	if validModelID(id) && (key == "" || !strings.Contains(id, key)) {
		if previous, ok := catalog[id]; !ok || len(previous.Levels) == 0 {
			catalog[id] = modelinfo.Parse(row, key)
		}
	}
}

func fetchModelsPage(ctx context.Context, client *http.Client, cfg ProviderConfig, cursor string) (modelsPage, error) {
	var page modelsPage
	query := url.Values{}
	switch cfg.Provider {
	case "claude":
		if cursor != "" {
			query.Set("after_id", cursor)
		}
	case "gemini":
		query.Set("key", cfg.APIKey)
		if cursor != "" {
			query.Set("pageToken", cursor)
		}
	}
	endpoint := cfg.BaseURL + "/models"
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return page, mapNetworkError(err)
	}
	req.Header.Set("Accept", "application/json")
	switch cfg.Provider {
	case "claude":
		req.Header.Set("x-api-key", cfg.APIKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	case "gemini":
		// Gemini 的发现接口用查询参数；请求 URL 和原始错误一律不对外返回。
	default:
		if cfg.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return page, mapNetworkError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp.StatusCode == 404 || resp.StatusCode == 405 {
			return page, apperr.New(apperr.CodeConnFailed, "该服务地址未提供模型列表接口，请检查服务地址")
		}
		return page, mapHTTPStatusError(resp.StatusCode, "")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxModelJSON+1))
	if err != nil {
		return page, mapNetworkError(err)
	}
	if len(raw) > maxModelJSON || json.Unmarshal(raw, &page) != nil {
		return page, apperr.New(apperr.CodeConnFailed, "模型列表格式无效或响应过大")
	}
	return page, nil
}
