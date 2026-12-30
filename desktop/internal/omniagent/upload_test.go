package omniagent

import (
	"testing"

	"omnimail/internal/agentupload"
)

func TestValidateUploadLimits(t *testing.T) {
	var sources []Source
	for i := 0; i < agentupload.MaxImages; i++ {
		sources = append(sources, Source{Kind: "upload", Mime: "image/png"})
	}
	if err := validateUploadLimits(sources); err != nil {
		t.Fatal(err)
	}
	if err := validateUploadLimits(append(sources, Source{Kind: "upload", Mime: "image/png"})); err == nil {
		t.Fatal("超过图片上限未拒绝")
	}
	var many []Source
	for i := 0; i <= agentupload.MaxFiles; i++ {
		many = append(many, Source{Kind: "upload", Mime: "text/plain"})
	}
	if err := validateUploadLimits(many); err == nil {
		t.Fatal("超过文件上限未拒绝")
	}
}

func TestCommandPermissionRequiresAbsoluteDir(t *testing.T) {
	if _, err := commandPermission(arguments{Command: "echo hi", Cwd: "relative"}); err == nil {
		t.Fatal("接受了相对工作目录")
	}
	detail, err := commandPermission(arguments{Command: "echo hi", TimeoutSeconds: 15})
	if err != nil || !contains(detail, "echo hi") || !contains(detail, "15 秒") {
		t.Fatal(detail, err)
	}
}

func TestRunCommandAllowsAdvancedModeIncludingBackground(t *testing.T) {
	if (&Run{AdvancedPermissions: true}).allows("run_command") != true {
		t.Fatal("开启高级权限的普通会话应允许 run_command")
	}
	if (&Run{}).allows("run_command") {
		t.Fatal("未开启高级权限时允许了 run_command")
	}
	if (&Run{AdvancedPermissions: true, Background: true}).allows("run_command") != true {
		t.Fatal("开启高级权限的后台自动化应允许 run_command")
	}
	if (&Run{Background: true}).allows("run_command") {
		t.Fatal("未开启高级权限的后台自动化允许了 run_command")
	}
	if (&Run{AdvancedPermissions: true, Skill: "schedule"}).allows("run_command") {
		t.Fatal("快捷技能允许了 run_command")
	}
	if (&Run{AdvancedPermissions: true, Background: true, Skill: "schedule"}).allows("run_command") {
		t.Fatal("带技能的后台任务允许了 run_command")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
