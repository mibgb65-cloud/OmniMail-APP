package agentharness

import (
	"context"
	"errors"
	"strings"
	"time"
)

func (d *CodexDriver) Probe(ctx context.Context, credMode, profileDir string) (EngineStatusDTO, error) {
	st := EngineStatusDTO{ID: "codex", Name: "OpenAI Codex CLI", ProtocolLabel: "codex app-server", CredentialMode: credMode, Models: []EngineModelOptionDTO{}}
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "codex")
	if err != nil {
		st.StatusSummary = "未检测到 Codex CLI"
		return st, nil
	}
	st.Installed = true
	st.ExecutablePath = DisplayBinaryPath(bin)
	env, err := buildCodexEnv(credMode, profileDir)
	if err != nil {
		st.ErrorMessage = err.Error()
		return st, nil
	}
	st.Version = ProbeVersionLine(ctx, bin, env, "--version")
	pCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	authed, authMode, defModel, models, pErr := d.probeAuthAndModels(pCtx, bin, env, profileDir)
	st.Authenticated = authed
	st.AuthMode = authMode
	st.DefaultModel = defModel
	if len(models) > 0 {
		st.Models = models
	}
	if pErr != nil && !errors.Is(pErr, ErrLoginRequired) {
		st.ErrorMessage = pErr.Error()
	}
	if authed || st.AuthMode == "api_gateway" || st.AuthMode == "api_key" {
		status := "已登录"
		if st.AuthMode == "api_key" || st.AuthMode == "api_gateway" {
			status = "API 接口已配置"
		}
		st.StatusSummary = strings.TrimSpace(st.Version + " · " + status)
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 待登录授权")
	}
	return st, nil
}

func (d *CodexDriver) probeAuthAndModels(ctx context.Context, bin string, env []string, profileDir string) (bool, string, string, []EngineModelOptionDTO, error) {
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return false, "", "", nil, err
	}
	var defModel string
	var authMode string
	var models []EngineModelOptionDTO
	err = d.withAppServer(ctx, bin, cwd, env, codexProbeArgs(), func(rpc *stdioRPC) error {
		if err := codexInit(rpc); err != nil {
			return err
		}
		var auth struct {
			Account            *struct{ Type string } `json:"account"`
			RequiresOpenAIAuth *bool                  `json:"requiresOpenaiAuth"`
		}
		accountErr := rpc.call("account/read", map[string]bool{"refreshToken": false}, false, &auth, nil)
		if accountErr == nil && auth.RequiresOpenAIAuth != nil && !*auth.RequiresOpenAIAuth {
			authMode = "api_gateway"
		} else if accountErr == nil && auth.Account != nil && auth.Account.Type != "" {
			authMode = "account"
			if strings.EqualFold(auth.Account.Type, "apiKey") {
				authMode = "api_key"
			}
		} else if codexHasConfiguredResponsesGateway(rpc) {
			authMode = "api_gateway"
		} else if accountErr != nil {
			return accountErr
		} else {
			return ErrLoginRequired
		}
		defModel, models = codexReadModels(rpc)
		return nil
	})
	if errors.Is(err, ErrLoginRequired) {
		return false, "", "", nil, ErrLoginRequired
	}
	return err == nil, authMode, defModel, models, err
}

func codexHasConfiguredResponsesGateway(rpc *stdioRPC) bool {
	type providerConfig struct {
		WireAPI                 string `json:"wire_api"`
		ExperimentalBearerToken string `json:"experimental_bearer_token"`
	}
	var response struct {
		Config struct {
			ModelProvider string `json:"model_provider"`
			Profile       string `json:"profile"`
			Profiles      map[string]struct {
				ModelProvider string `json:"model_provider"`
			} `json:"profiles"`
			ModelProviders map[string]providerConfig `json:"model_providers"`
		} `json:"config"`
	}
	if err := rpc.call("config/read", map[string]bool{"includeLayers": false}, false, &response, nil); err != nil {
		return false
	}
	providerID := response.Config.ModelProvider
	if providerID == "" && response.Config.Profile != "" {
		providerID = response.Config.Profiles[response.Config.Profile].ModelProvider
	}
	provider, ok := response.Config.ModelProviders[providerID]
	return ok && (provider.WireAPI == "" || strings.EqualFold(provider.WireAPI, "responses")) &&
		strings.TrimSpace(provider.ExperimentalBearerToken) != ""
}
