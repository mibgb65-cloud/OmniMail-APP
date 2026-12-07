package agentharness

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/config"
)

func discoverClaudeModels(credMode, isoHome string) (string, []EngineModelOptionDTO) {
	cfgDir := filepath.Join(isoHome, ".claude")
	if credMode != config.AgentCredentialIsolated {
		if envDir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); envDir != "" {
			cfgDir = envDir
		} else if home, err := os.UserHomeDir(); err == nil && home != "" {
			cfgDir = filepath.Join(home, ".claude")
		}
	}
	var parsed struct {
		Model       string            `json:"model"`
		Env         map[string]string `json:"env"`
		ModelPicker struct {
			ReplaceBuiltIn bool `json:"replaceBuiltInOptions"`
			Options        []struct {
				Model string `json:"model"`
				Label string `json:"label"`
			} `json:"options"`
		} `json:"modelPicker"`
	}
	if cfgDir != "" {
		if raw, err := os.ReadFile(filepath.Join(cfgDir, "settings.json")); err == nil && len(raw) <= 1<<20 {
			_ = json.Unmarshal(raw, &parsed)
		}
	}
	defModel := strings.TrimSpace(parsed.Model)
	if defModel == "" && parsed.Env != nil {
		defModel = strings.TrimSpace(parsed.Env["ANTHROPIC_MODEL"])
	}
	seen := make(map[string]bool)
	out := make([]EngineModelOptionDTO, 0, len(parsed.ModelPicker.Options)+4)
	add := func(id, label string) {
		id = strings.TrimSpace(id)
		if id == "" || len(id) > 128 || seen[id] || len(out) >= 200 {
			return
		}
		seen[id] = true
		lbl := strings.TrimSpace(label)
		if lbl == "" {
			lbl = id
		}
		out = append(out, EngineModelOptionDTO{ID: id, Label: lbl, IsDefault: id == defModel})
	}
	if defModel != "" {
		add(defModel, defModel)
	}
	for _, opt := range parsed.ModelPicker.Options {
		add(opt.Model, opt.Label)
	}
	if !parsed.ModelPicker.ReplaceBuiltIn || len(out) == 0 {
		add("sonnet", "Claude Sonnet (sonnet)")
		add("opus", "Claude Opus (opus)")
		add("haiku", "Claude Haiku (haiku)")
	}
	if defModel == "" && len(out) > 0 {
		defModel = out[0].ID
		out[0].IsDefault = true
	}
	return defModel, out
}

func discoverAgyModels(ctx context.Context, resolvedBin string, env []string) (string, []EngineModelOptionDTO) {
	mCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := BuildCommand(mCtx, resolvedBin, "models")
	cmd.Env = env
	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = io.Discard
	configureChildProcess(cmd)
	if err := cmd.Start(); err != nil {
		return "", []EngineModelOptionDTO{}
	}
	cleanup := bindProcessGuard(cmd)
	_ = cmd.Wait()
	cleanup()

	seen := make(map[string]bool)
	var out []EngineModelOptionDTO
	for _, rawLine := range strings.Split(outBuf.String(), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "Fetching ") {
			continue
		}
		id, label := line, line
		if tab := strings.IndexByte(line, '\t'); tab > 0 {
			id = strings.TrimSpace(line[:tab])
			label = strings.TrimSpace(line[tab+1:])
		}
		if id == "" || len(id) > 128 || strings.ContainsAny(id, " \t") || seen[id] {
			continue
		}
		seen[id] = true
		if label == "" {
			label = id
		}
		out = append(out, EngineModelOptionDTO{ID: id, Label: label, IsDefault: len(out) == 0})
	}
	defModel := ""
	if len(out) > 0 {
		defModel = out[0].ID
	}
	return defModel, out
}

func discoverCodeBuddyModels(credMode, isoHome string) (string, []EngineModelOptionDTO) {
	home := isoHome
	if credMode != config.AgentCredentialIsolated {
		home, _ = os.UserHomeDir()
	}
	var parsed struct {
		Model string            `json:"model"`
		Env   map[string]string `json:"env"`
	}
	for _, dirName := range []string{".codebuddy", ".workbuddy"} {
		if home == "" {
			break
		}
		if raw, err := os.ReadFile(filepath.Join(home, dirName, "settings.json")); err == nil && len(raw) <= 1<<20 {
			if json.Unmarshal(raw, &parsed) == nil && (parsed.Model != "" || len(parsed.Env) > 0) {
				break
			}
		}
	}
	defModel := strings.TrimSpace(parsed.Model)
	if defModel == "" && parsed.Env != nil {
		defModel = strings.TrimSpace(parsed.Env["CODEBUDDY_MODEL"])
	}
	if defModel == "" || defModel == "default-model" {
		defModel = "auto"
	}
	presets := []struct{ id, label string }{
		{"auto", "Auto · 智能路由 (auto)"},
		{"deepseek-v3-2-volc", "DeepSeek V3.2"},
		{"glm-5.1", "智谱 GLM-5.1"},
		{"glm-5.0-turbo", "智谱 GLM-5.0 Turbo"},
		{"glm-5v-turbo", "智谱 GLM-5V Turbo"},
		{"kimi-k2.5", "月之暗面 Kimi K2.5"},
		{"minimax-m2.7", "MiniMax M2.7"},
		{"hy4-preview", "混元 HY-4 Preview"},
		{"hy3", "混元 HY-3"},
		{"hunyuan-2.0-instruct", "混元 2.0 Instruct（企业云托管）"},
		{"codewise-chat", "CodeWise Chat（私有化企业版）"},
	}
	seen := make(map[string]bool, len(presets)+1)
	out := make([]EngineModelOptionDTO, 0, len(presets)+1)
	if defModel != "" {
		for _, p := range presets {
			if p.id == defModel {
				seen[p.id] = true
				out = append(out, EngineModelOptionDTO{ID: p.id, Label: p.label, IsDefault: true})
				break
			}
		}
		if !seen[defModel] {
			seen[defModel] = true
			out = append(out, EngineModelOptionDTO{ID: defModel, Label: defModel, IsDefault: true})
		}
	}
	for _, p := range presets {
		if !seen[p.id] {
			seen[p.id] = true
			out = append(out, EngineModelOptionDTO{ID: p.id, Label: p.label, IsDefault: p.id == defModel})
		}
	}
	return defModel, out
}
