package ai

import (
	"context"
	"crypto/sha256"
	"slices"
	"strings"
	"time"

	"omnimail/internal/ai/modelinfo"
	"omnimail/internal/apperr"
	"omnimail/internal/profilemgr"
)

func catalogKey(cfg ProviderConfig) [32]byte {
	return sha256.Sum256([]byte(cfg.Provider + "\x00" + cfg.BaseURL + "\x00" + cfg.APIKey))
}

// 仅在当前工作空间内共享规范化端点和凭据完全相同的发现结果。
func SessionModels(ctx context.Context, sess *profilemgr.Session, cfg ProviderConfig, refresh bool) (modelinfo.Catalog, error) {
	return sess.ModelCatalog.Load(ctx, catalogKey(cfg), refresh, func() (modelinfo.Catalog, error) {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		return discoverProviderModels(ctx, providerHTTPClient(15*time.Second), cfg)
	})
}

func ModelEfforts(sess *profilemgr.Session, cfg ProviderConfig) modelinfo.Efforts {
	if sess.ModelCatalog == nil {
		return modelinfo.Efforts{}
	}
	return sess.ModelCatalog.Lookup(catalogKey(cfg), cfg.Model)
}

func ValidateAgentEffort(sess *profilemgr.Session, cfg ProviderConfig, effort string) error {
	if effort == "" || slices.Contains(ModelEfforts(sess, cfg).Levels, effort) {
		return nil
	}
	return apperr.New(apperr.CodeInvalidInput, "当前模型未提供此思考强度，请重新选择")
}

func setAgentEffort(provider, effort string, body agentObject) error {
	if effort == "" {
		return nil
	}
	// 恢复的任务沿用提交时已核对的值，重启后无需重新请求模型列表。
	if !modelinfo.ValidID(effort) {
		return ErrAgentProtocol
	}
	switch provider {
	case "claude":
		body["output_config"] = agentObject{"effort": effort}
	case "gemini":
		generation := body["generationConfig"].(agentObject)
		generation["thinkingConfig"] = agentObject{"thinkingLevel": strings.ToUpper(effort)}
	default:
		body["reasoning_effort"] = effort
		if provider == "openai" {
			// 推理模型使用包含思考与正文的总输出上限。
			body["max_completion_tokens"] = body["max_tokens"]
			delete(body, "max_tokens")
		}
	}
	return nil
}
