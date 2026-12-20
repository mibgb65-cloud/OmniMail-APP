# TASK-20261209-002 修复 macOS Dock 启动时 CLI 路径解析与子进程 PATH 缺失（Issue #117）

- **状态**：Completed
- **创建日期**：2026-12-09
- **完成日期**：2026-12-09
- **关联 Issue**：[#117](https://github.com/mibgb65-cloud/OmniMail-APP/issues/117)
- **实现分支**：`fix/issue-117-macos-cli-path`（`desktop/` 全量 `go vet` / `go test ./...` 与三平台交叉校验通过）

## 根因与实际改动

- **根因**：
  1. 在 macOS GUI 会话中从 Dock 启动 OmniMail 时，父进程 `PATH` 仅为 `/usr/bin:/bin:/usr/sbin:/sbin`；`ResolveTrustedBinary` 未配置显式路径时仅调用 `exec.LookPath`，导致安装在 `~/.local/bin`、`/opt/homebrew/bin`、`/usr/local/bin` 等目录的 `agy`、`claude`、`codex`、`codebuddy` CLI 无法被探测到。
  2. `BuildSanitizedEnv`、`buildEngineEnv`（`isolated` 模式）直接原样透传父进程 `PATH`，即便解析到脚本入口，使用 `#!/usr/bin/env node` 的 Node 系 CLI 子进程也会因 `cmd.Env` 中缺少 `node` 所在目录（尤其在 `isolated` 模式覆写子进程 `HOME` 后）而启动失败；`codebuddy` 的 `resolveTrustedNodeBin` / `resolveTrustedNpmCommand` 在非 Windows 平台同样仅依赖 `exec.LookPath`。
- **方案**：
  - `desktop/internal/agentharness/unix_cli_paths.go`（新增，175 行）：集中提供 macOS / Unix 受控二进制目录清单（`~/.local/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、nvm/fnm/Volta/mise/pnpm/npm-global/Cargo/`Antigravity.app` 等）、`resolveUnixFallbackBinary` 与 `buildChildEnvPath`。严格保持 `sandbox.go` 安全边界：仅接受单层合法命令名与绝对路径常规可执行文件（拒绝非可执行文件、目录、路径穿越，以及父目录或目标文件带 world-writable `0o002` 权限的风险目标），且始终基于宿主真实用户目录计算回退路径，Windows 零影响。
  - `desktop/internal/agentharness/sandbox.go`（182 行）与 `login_helpers.go`（193 行）：`ResolveTrustedBinary` 在非 Windows `exec.LookPath` 未命中时回退至 `resolveUnixFallbackBinary`；`BuildSanitizedEnv` 与 `buildEngineEnv`（含 `isolated` 模式）统一调用 `buildChildEnvPath` 在保留现有 `PATH` 顺序的前提下安全去重补齐标准受控目录。
  - `desktop/internal/agentharness/codebuddy_paths.go`（160 行）与 `codebuddy_bootstrap.go`（85 行）：为非 Windows `node` / `npm` 查找接入同一受控回退逻辑，并补齐 macOS / Linux 下 `~/.npm-global/lib` 与 `~/.nvm/versions/node/<ver>/lib` 全局脚本候选。
  - `desktop/internal/agentharness/unix_cli_paths_test.go`（新增，195 行）：覆盖 macOS Dock 最小 `PATH` 下 `agy`/`claude`/`codex`/`cbc`/`nvm` 回退命中、不安全权限与路径穿越拒绝、`reuse_local` 与 `isolated` 子进程 `PATH` 补齐、Windows 原样透传，以及 Unix 下 `#!/usr/bin/env node` 端到端探测。

## 验证结果

- `gofmt -l .`：通过（0 未格式化文件，所有改动与新增 `.go` 文件均 `<= 200` 行）
- `CGO_ENABLED=0 go vet ./...`：通过
- `CGO_ENABLED=0 go test ./...`（`desktop/` 全量包）：全部通过
- `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet -tags "purego" ./...` 与 `go build -tags "production,purego"`：通过
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go vet -tags "purego,gtk3" ./...`：通过

## 未验证事项

- macOS 实体机 Dock 双击启动 `.app` 包的 GUI 手工点按验收（已通过注入 macOS GUI 最小 `PATH` 与目录树单元测试及 `GOOS=darwin` 交叉编译验证）。
