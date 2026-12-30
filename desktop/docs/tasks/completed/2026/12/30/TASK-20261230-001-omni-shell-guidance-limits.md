# TASK-20261230-001 · 前置 shell 命令指引与执行限制

## 原始需求

学习 Codex CLI，提前处理好 shell 的命令指示和限制，避免模型在输出中文或执行命令时反复试探、出现乱码。

## 范围

- Omni AI `run_command` 的工具声明与系统提示提前说明当前平台 shell、语法、编码、工作目录、非交互、超时和输出限制。
- Windows 改用 PowerShell 并固定 UTF-8 输出编码，补充非交互环境变量；Unix 沿用 `/bin/sh` 并禁用分页器等交互行为。
- 审批详情补充 shell 与执行方式，更新测试与现有文档。
- 不涉及 Android / iOS，不创建 Git 提交，不启动应用。

## 当前行为（改动前）

- `run_command` 工具声明只说明“本机执行命令行并返回输出”，系统提示只有一句权限提醒。
- 模型不知道当前是 Windows `cmd.exe` 还是 `/bin/sh`，也不清楚 stdin 为空、每次独立执行、输出上限和禁止交互式命令。
- Windows 直接用 `cmd.exe /d /s /c` 执行，未强制 UTF-8，中文输出在部分代码页下会乱码。
- 命令环境继承父进程，分页器、Git 交互提示等可能阻塞到超时。

## 实现计划

1. 新增按平台生成的 shell 指引，在高级权限可用时注入系统提示：平台 shell 与语法、UTF-8、非交互、`cwd`、独立执行、超时与输出上限、输出不可信等。
2. 工具声明和审批详情补充平台 shell、非交互和 `cwd` 限制。
3. 执行层在 Windows 改用经验证的 PowerShell 非交互模式固定 UTF-8 输出并保留退出码，统一设置分页器、Git 交互提示、Python UTF-8 等默认环境变量（已有环境变量优先保留）。
4. 新增平台 shell 指引、中文输出与审批详情测试，更新 ADR-011、本地集成与测试文档，验证后归档。

## 完成情况

1. 平台指引：新增 `shell_guide.go`，高级权限可用时注入系统提示；说明 Windows PowerShell 语法（含 5.1 不支持 `&&`/`||`、需要时显式 `cmd /c`）、Unix `/bin/sh` 语法、UTF-8、非交互、`cwd`、独立执行、超时、32 KiB 输出上限和不可信边界；工具声明同步说明平台 shell 与限制。
2. 执行层：Windows 改用 PowerShell（`-NoLogo -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command`），启动时固定 `[Console]::OutputEncoding` 与 `$OutputEncoding` 为无 BOM UTF-8，并追加退出码保留逻辑；补充 `PAGER=cat`、`GIT_PAGER=cat`、`GIT_TERMINAL_PROMPT=0`、`NO_COLOR=1`、Python UTF-8 等默认环境变量，已有变量优先；Unix 设置 `TERM=dumb`。
3. 审批详情：显示 shell 名称、非交互与超时，仍展示工作目录和原命令。
4. 测试与文档：新增 `command_test.go` 覆盖平台指引、工具声明/审批详情、环境变量保留、中文 UTF-8 输出和退出码保留；更新 ADR-011、本地集成、测试说明和当前计划。

## 验证结果

- `gofmt -l .` 无输出，`go vet ./...` 通过。
- `go test ./... -count=1` 全部包通过（`services` 54.7s），含命令、自动化审批与 CLI 权限测试。
- 实测本机 Windows `echo 你好` 经 `runCommand` 输出 `你好` 且无替换字符；`cmd /c exit 7` 保留退出码 7。
- 已核查修改的 Go 文件均不超过 200 行。未启动桌面应用，未创建 Git 提交。
