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
	cmd.WaitDelay = 2 * time.Second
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
