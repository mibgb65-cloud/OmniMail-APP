package agentharness

import (
	"context"
	"errors"
	"strings"
)

type codexSkill struct {
	Name, Description, ShortDescription, Path string
	Enabled                                   bool
}

// 技能路径只能取自当前工作目录的 app-server 清单，界面仅传名称。
func codexSkills(rpc *stdioRPC, cwd string, refresh bool) ([]codexSkill, error) {
	var response struct {
		Data []struct{ Skills []codexSkill }
	}
	if err := rpc.call("skills/list", map[string]any{"cwds": []string{cwd}, "forceReload": refresh}, false, &response, nil); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var list []codexSkill
	for _, entry := range response.Data {
		for _, sk := range entry.Skills {
			if sk.Name == "" || len(sk.Name) > 128 || strings.ContainsAny(sk.Name, "/\\ \t\r\n$") || sk.Path == "" || seen[sk.Name] {
				continue
			}
			seen[sk.Name] = true
			list = append(list, sk)
		}
	}
	return list, nil
}

func codexTurnInput(rpc *stdioRPC, req TurnRequest, cwd string, imagePaths []string) ([]map[string]any, error) {
	input := []map[string]any{{"type": "text", "text": req.Prompt}}
	for _, path := range imagePaths {
		input = append(input, map[string]any{"type": "localImage", "path": path})
	}
	if !strings.HasPrefix(req.SkillID, "codex:") {
		return input, nil
	}
	skills, err := codexSkills(rpc, cwd, false)
	if err != nil {
		return nil, err
	}
	for _, sk := range skills {
		if sk.Enabled && req.SkillID == "codex:"+sk.Name {
			return append(input, map[string]any{"type": "skill", "name": sk.Name, "path": sk.Path}), nil
		}
	}
	return nil, errors.New("所选 Codex 技能已不可用，请刷新技能列表")
}

func (d *CodexDriver) ListSkills(ctx context.Context, mode, profileDir, kb string) ([]SkillMetaDTO, error) {
	list := []SkillMetaDTO{}
	err := d.withWorkspace(ctx, mode, profileDir, kb, func(rpc *stdioRPC, cwd string) error {
		skills, err := codexSkills(rpc, cwd, true)
		if err != nil {
			return err
		}
		for _, sk := range skills {
			list = append(list, SkillMetaDTO{Disabled: !sk.Enabled, ID: "codex:" + sk.Name, Slash: "$" + sk.Name, Title: sk.Name, Description: firstNonEmpty(sk.ShortDescription, sk.Description)})
		}
		return nil
	})
	return list, err
}

func (d *CodexDriver) SetSkillEnabled(ctx context.Context, mode, profileDir, kb, id string, enabled bool) error {
	return d.withWorkspace(ctx, mode, profileDir, kb, func(rpc *stdioRPC, cwd string) error {
		skills, err := codexSkills(rpc, cwd, true)
		if err != nil {
			return err
		}
		for _, skill := range skills {
			if "codex:"+skill.Name != id {
				continue
			}
			if skill.Enabled == enabled {
				return nil
			}
			var reply struct{ EffectiveEnabled *bool }
			if err := rpc.call("skills/config/write", map[string]any{"path": skill.Path, "enabled": enabled}, false, &reply, nil); err != nil {
				return err
			}
			if reply.EffectiveEnabled == nil || *reply.EffectiveEnabled != enabled {
				return errors.New("此技能由当前 Codex 配置管理")
			}
			return nil
		}
		return errors.New("所选 Codex 技能已不可用，请刷新技能列表")
	})
}

func (d *CodexDriver) withWorkspace(ctx context.Context, mode, profileDir, kb string, fn func(*stdioRPC, string) error) error {
	bin, err := ResolveTrustedBinary(d.BinaryOverride, "codex")
	if err != nil {
		return err
	}
	env, err := buildCodexEnv(mode, profileDir)
	if err != nil {
		return err
	}
	cwd, err := ResolveWorkingDir(profileDir, kb)
	if err != nil {
		return err
	}
	return d.withAppServer(ctx, bin, cwd, env, codexProbeArgs(), func(rpc *stdioRPC) error {
		if err := codexInit(rpc); err != nil {
			return err
		}
		return fn(rpc, cwd)
	})
}
