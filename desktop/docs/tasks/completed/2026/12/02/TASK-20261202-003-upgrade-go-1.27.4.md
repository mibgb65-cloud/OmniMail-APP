# 升级项目 Go 工具链与模块基线至 Go 1.27.4

- 状态：Completed（实现提交 `f103612`，自动化门禁与跨平台交叉编译全部通过，通过 PR 合入 `dev`）
- 原始需求：将项目所使用的 Go 版本从 `1.26`（本地 `1.26.2`、`go.mod` `1.26.0`、CI `'1.26.x'`）升级到 `Go 1.27.4`。
- 范围：
  - 模块基线与锁文件：[desktop/go.mod](../../../../../../go.mod)、[desktop/go.sum](../../../../../../go.sum)。
  - 本地代码生成与构建 CLI：使用 `go1.27.4` 重新编译安装 `wails3@v3.1.0` 与 `task@v3.53.1`。
  - CI 与发版流水线：[.github/workflows/ci.yml](../../../../../../../.github/workflows/ci.yml)、[.github/workflows/release.yml](../../../../../../../.github/workflows/release.yml)。
  - 工程与架构基线文档：[README.md](../../../../../../../README.md)、[docs/architecture/TECH_STACK.md](../../../../../architecture/TECH_STACK.md)、[docs/development/BUILD.md](../../../../../development/BUILD.md)、[docs/plans/CURRENT.md](../../../../../plans/CURRENT.md)。

## 实际改动

- **模块与工具链锁定**：[desktop/go.mod](../../../../../../go.mod) 更新为 `go 1.27.0` 与 `toolchain go1.27.4` 并完成 `go mod tidy`；本机 `wails3`（`v3.1.0`）与 `task`（`v3.53.1`）均已使用 `go1.27.4` 重编安装，消除 `go/packages` 与 `go/types` 跨次版本导出数据差异。
- **CI / Release 对齐**：[ci.yml](../../../../../../../.github/workflows/ci.yml) 与 [release.yml](../../../../../../../.github/workflows/release.yml) 共 4 处 `actions/setup-go@v5` 全部切换至 `go-version: '1.27.x'`。
- **文档基线同步**：更新 [README.md](../../../../../../../README.md)、[TECH_STACK.md](../../../../../architecture/TECH_STACK.md)、[BUILD.md](../../../../../development/BUILD.md) 与 [CURRENT.md](../../../../../plans/CURRENT.md) 中的 Go 1.27 描述。

## 实际验证

- `go version -m` 核验 `wails3.exe`、`task.exe` 及构建产物 `desktop/bin/omnimail.exe` 均为 `go1.27.4`。
- `task verify` 全绿通过：Wails 绑定（13 Services、181 Methods、135 Models、0 警告）、`gofmt`、Prettier、ESLint（0 errors）、TypeScript、Vite 构建、170 个 Node 单测、44 个 Vitest 单测、`go vet ./...` 与全量 25 个 Go 包单测全部通过。
- 跨平台纯 Go（`CGO_ENABLED=0` + `-tags "production,purego"`）交叉编译校验通过：`darwin/arm64`、`darwin/amd64`、`linux/amd64`、`linux/arm64` 的 `go vet` 与 `go build` 均退出 `0`，确认 `refraction-networking/utls`、`ebitengine/purego`、`modernc.org/sqlite` 在 Go 1.27.4 下完全兼容。
- **未验证事项**：未启动桌面 GUI 窗口，未打包发布安装程序，也未创建 Git 提交。

关联：[技术栈](../../../../../architecture/TECH_STACK.md) · [构建与启动](../../../../../development/BUILD.md)
