# TASK-20261129-009：适配 updater 单测在 macOS 下的 `.dmg` 资产夹具

- 状态：Completed
- 实现提交：`6f1a574`
- 需求：PR #13 在 Windows `verify` 全绿后，在 `macos-15` 运行 `verify-macos` 的 `go test ./...` 时，`omnimail/internal/updater` 的 `TestDualChannelReleaseSelectionAndErrors` 与 `TestDownloadSHA256VerifyAndUntrustedDomainIntercept` 因测试夹具仅构造了 `.exe` 安装包，导致在 `darwin`（要求 `.dmg`）下未能匹配资产及拒绝启动下载。
- 范围：
  - 更新 `desktop/internal/updater/updater_test.go`（174 行，符合 `<= 200` 行规范），在模拟 GitHub Release 资产中同时提供 Windows `.exe` 与 macOS `.dmg` 资产，并在下载 SHA-256 校验用例中按 `runtime.GOOS` 使用当前平台合法的安装包文件名；
  - 执行 `darwin` 双架构交叉编译与全量 `task verify` 验证通过后归档并推送更新 PR #13。

## 交付与验证

- 已更新 `desktop/internal/updater/updater_test.go` 使其同时覆盖双平台资产筛选与当前运行平台 `.exe` / `.dmg` 后缀强校验。
- 本地 `GOOS=darwin`（`arm64` / `amd64` `production,purego`）交叉编译、`updater` 测试编译与全量 `task verify` 全部通过。
- 关联文档：[架构概览](../../../../../architecture/OVERVIEW.md)、[状态同步与合入任务](TASK-20261129-007-sync-current-plan-and-merge-dev.md)。
