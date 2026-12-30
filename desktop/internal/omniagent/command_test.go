package omniagent

import (
	"context"
	"runtime"
	"slices"
	"strings"
	"testing"

	"omnimail/internal/config"
)

func TestShellGuideCoversPlatformAndLimits(t *testing.T) {
	guide := shellGuide()
	for _, want := range []string{shellName(), "run_command", "非交互", "cwd", "32 KiB", "timeoutSeconds", "不可信"} {
		if !strings.Contains(guide, want) {
			t.Fatalf("shell guide missing %q:\n%s", want, guide)
		}
	}
	if runtime.GOOS == "windows" {
		for _, want := range []string{"PowerShell", "UTF-8", "chcp", "5.1", "cmd /c"} {
			if !strings.Contains(guide, want) {
				t.Fatalf("windows shell guide missing %q", want)
			}
		}
	} else if !strings.Contains(guide, "POSIX sh") {
		t.Fatalf("unix shell guide missing POSIX sh: %s", guide)
	}
	on := (&Run{AdvancedPermissions: true}).instruction()
	if !strings.Contains(on, "命令规则：") {
		t.Fatal("开启高级权限时系统提示缺少命令规则")
	}
	off := (&Run{}).instruction()
	if strings.Contains(off, "命令规则：") {
		t.Fatal("关闭高级权限时仍注入命令规则")
	}
}

func TestCommandToolDescriptionAndPermissionDetail(t *testing.T) {
	var toolDesc string
	for _, def := range definitions {
		if def.Name == "run_command" {
			toolDesc = def.Desc
		}
	}
	if !strings.Contains(toolDesc, shellName()) || !strings.Contains(toolDesc, "非交互") {
		t.Fatalf("run_command 声明缺少 shell 或限制: %s", toolDesc)
	}
	detail, err := commandPermission(arguments{Command: "echo hi", TimeoutSeconds: 15})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{shellName(), "非交互", "15 秒", "echo hi"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("命令确认详情缺少 %q: %s", want, detail)
		}
	}
}

func TestCommandEnvDefaultsPreserveInherited(t *testing.T) {
	env := commandEnv([]string{"PAGER=less", "PATH=/bin"})
	if !slices.Contains(env, "PAGER=less") || !slices.Contains(env, "PATH=/bin") {
		t.Fatalf("覆盖了已有环境变量: %v", env)
	}
	for _, want := range []string{"GIT_TERMINAL_PROMPT=0", "NO_COLOR=1", "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8"} {
		if !slices.Contains(env, want) {
			t.Fatalf("缺少默认环境变量 %s: %v", want, env)
		}
	}
	if runtime.GOOS != "windows" && !slices.Contains(env, "TERM=dumb") {
		t.Fatalf("Unix 缺少 TERM=dumb: %v", env)
	}
}

func TestRunCommandUTF8Output(t *testing.T) {
	command := "printf '%s\\n' 你好"
	if runtime.GOOS == "windows" {
		command = "echo 你好"
	}
	i := invocation{
		settings: config.AppSettings{OmniAdvancedPermissions: true},
		args:     arguments{Command: command, TimeoutSeconds: 30},
	}
	out, err := i.runCommand(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "你好") || strings.Contains(out, "\uFFFD") {
		t.Fatalf("中文输出异常: %q", out)
	}
}

func TestRunCommandExitCodePreserved(t *testing.T) {
	command := "sh -c 'exit 7'"
	if runtime.GOOS == "windows" {
		command = "cmd /c exit 7"
	}
	i := invocation{
		settings: config.AppSettings{OmniAdvancedPermissions: true},
		args:     arguments{Command: command, TimeoutSeconds: 30},
	}
	out, err := i.runCommand(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "退出码：7") {
		t.Fatalf("未保留命令退出码: %q", out)
	}
}
