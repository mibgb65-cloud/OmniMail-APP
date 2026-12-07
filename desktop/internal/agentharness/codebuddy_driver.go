package agentharness

import (
	"context"
	"errors"
	"strings"
	"time"

	"omnimail/internal/config"
)

type CodeBuddyDriver struct {
	BinaryOverride string
}

func NewCodeBuddyDriver() *CodeBuddyDriver { return &CodeBuddyDriver{} }

func (d *CodeBuddyDriver) ID() string { return "codebuddy" }

func (d *CodeBuddyDriver) Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error) {
	authMode, endpoint := resolveCodeBuddyAuthConfig(profileDir)
	modeLabel := codeBuddyModeLabel(authMode)
	st := EngineStatusDTO{
		ID:              "codebuddy",
		Name:            "WorkBuddy / CodeBuddy",
		ProtocolLabel:   "stream-json · MCP",
		CredentialMode:  credMode,
		DesktopDetected: isWorkBuddyDesktopInstalled(),
		Models:          []EngineModelOptionDTO{},
	}
	bin, err := d.resolveBinary()
	if err != nil {
		st.CanAutoInstall = canBootstrapCodeBuddyCLI()
		switch {
		case st.DesktopDetected && st.CanAutoInstall:
			st.StatusSummary = "已检测到本机 WorkBuddy · 点击即可启用协同组件并登录"
		case st.CanAutoInstall:
			st.StatusSummary = "支持一键安装官方协同组件并扫码登录"
		default:
			st.StatusSummary = "未检测到 codebuddy CLI（npm i -g @tencent-ai/codebuddy-code）"
		}
		return st, nil
	}
	st.Installed = true
	st.ExecutablePath = DisplayBinaryPath(bin)
	env, isoHome, err := buildEngineEnv(credMode, profileDir, "codebuddy")
	if err != nil {
		st.ErrorMessage = err.Error()
		return st, nil
	}
	st.Version = ProbeVersionLine(ctx, bin, env, "--version")
	st.DefaultModel, st.Models = discoverCodeBuddyModels(credMode, isoHome)

	if authMode == config.CodebuddyAuthSelfHosted && endpoint == "" {
		st.StatusSummary = strings.TrimSpace(st.Version + " · " + modeLabel + " · 请填写企业专属域名")
		return st, nil
	}

	pCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	authed, pErr := d.probeACPAuth(pCtx, bin, env, profileDir, authMode, endpoint)
	st.Authenticated = authed
	if pErr != nil && !errors.Is(pErr, ErrLoginRequired) {
		st.ErrorMessage = pErr.Error()
	}
	if authed {
		st.StatusSummary = strings.TrimSpace(st.Version + " · " + modeLabel + " · 凭据已就绪")
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · " + modeLabel + " · 待登录授权")
	}
	return st, nil
}

func (d *CodeBuddyDriver) StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error) {
	authMode, endpoint := resolveCodeBuddyAuthConfig(profileDir)
	if authMode == config.CodebuddyAuthSelfHosted && endpoint == "" {
		return nil, errors.New("请先填写企业专属域名（例如 https://corp.sso.copilot.tencent.com）后再点击登录授权")
	}
	env, _, err := buildEngineEnv(credMode, profileDir, "codebuddy")
	if err != nil {
		return nil, err
	}
	cwd, err := ResolveWorkingDir(profileDir, "")
	if err != nil {
		return nil, err
	}
	return newAsyncLoginHandle(ctx, func(runCtx context.Context) error {
		bin, bErr := d.resolveBinary()
		if bErr != nil {
			installedBin, iErr := bootstrapManagedCodeBuddyCLI(runCtx)
			if iErr != nil {
				return iErr
			}
			bin = installedBin
		}
		return runCodeBuddyACPLogin(runCtx, bin, cwd, env, profileDir, authMode, endpoint, openURL)
	}), nil
}

func (d *CodeBuddyDriver) resolveBinary() (string, error) {
	if strings.TrimSpace(d.BinaryOverride) != "" {
		return ResolveTrustedBinary(d.BinaryOverride, "codebuddy")
	}
	return resolveStandaloneCodeBuddyCLI()
}
