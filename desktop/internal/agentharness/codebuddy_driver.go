package agentharness

import (
	"context"
	"errors"
	"strings"
	"time"
)

type CodeBuddyDriver struct {
	BinaryOverride string
}

func NewCodeBuddyDriver() *CodeBuddyDriver { return &CodeBuddyDriver{} }

func (d *CodeBuddyDriver) ID() string { return "codebuddy" }

func (d *CodeBuddyDriver) Probe(ctx context.Context, credMode string, profileDir string) (EngineStatusDTO, error) {
	st := EngineStatusDTO{
		ID:             "codebuddy",
		Name:           "WorkBuddy / CodeBuddy",
		ProtocolLabel:  "stream-json · MCP",
		CredentialMode: credMode,
		Models:         []EngineModelOptionDTO{},
	}
	bin, err := d.resolveBinary()
	if err != nil {
		st.CanAutoInstall = canBootstrapCodeBuddyCLI()
		if st.CanAutoInstall {
			st.StatusSummary = "尚未安装独立 CodeBuddy CLI · 支持一键安装并扫码授权"
		} else {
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

	pCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	authed, pErr := d.probeACPAuth(pCtx, bin, env, profileDir)
	st.Authenticated = authed
	if pErr != nil && !errors.Is(pErr, ErrLoginRequired) {
		st.ErrorMessage = pErr.Error()
	}
	if authed {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 腾讯混元/DeepSeek · 凭据已就绪")
	} else {
		st.StatusSummary = strings.TrimSpace(st.Version + " · 待微信/腾讯云扫码授权")
	}
	return st, nil
}

func (d *CodeBuddyDriver) StartLogin(ctx context.Context, credMode string, profileDir string, openURL func(string) error) (LoginHandle, error) {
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
		return runCodeBuddyACPLogin(runCtx, bin, cwd, env, openURL)
	}), nil
}

func (d *CodeBuddyDriver) resolveBinary() (string, error) {
	if strings.TrimSpace(d.BinaryOverride) != "" {
		return ResolveTrustedBinary(d.BinaryOverride, "codebuddy")
	}
	return resolveStandaloneCodeBuddyCLI()
}
