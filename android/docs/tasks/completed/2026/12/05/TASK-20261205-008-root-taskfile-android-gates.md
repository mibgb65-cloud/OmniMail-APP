# TASK-20261205-008：根 Taskfile 接入 Android 独立测试、Lint 与构建门禁

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`BUILD.md`](../../../../../development/BUILD.md) · [`TESTING.md`](../../../../../development/TESTING.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md) · [`PRD.md`](../../../../../product/PRD.md)

## 1. 实施内容与工程决策

1. **命名空间解耦接入**：在仓库根 [`Taskfile.yml`](../../../../../../../Taskfile.yml) 顶部通过 `includes.android`（`optional: true`，`dir: ./android`）挂载新建的 [`android/Taskfile.yml`](../../../../../../Taskfile.yml)，既保持根 `Taskfile.yml` 行数（`193` 行）低于 `200` 行上限，又使桌面端既有 `task build` / `task test` / `task verify` 完全零改动、零耦合。
2. **跨平台与 JDK 21 自愈探测**：`android/Taskfile.yml` 按 `platforms: [windows]` 与 `[linux, darwin]` 分派 `gradlew.bat` / `./gradlew`；在 Windows 本机未设置 `JAVA_HOME` 或系统默认指向不兼容 Gradle 8.14 的高版本 JDK 25 时自动切换至本机 `D:\Java21`，同时完整兼容 CI 标准 `JAVA_HOME` 注入。
3. **提供 5 个任务入口**：`task android:test`、`task android:lint`、`task android:build`、`task android:release` 与组合门禁 `task android:verify`，并同步更新 [`BUILD.md`](../../../../../development/BUILD.md)。

## 2. 验证记录

- 仓库根目录执行 `task --list` 正常列出全部 `android:*` 任务；
- 实测顺序运行 `task android:test`、`task android:lint`、`task android:build` 全部 `BUILD SUCCESSFUL`（退出码 `0`）；
- 文档相对链接扫描 `0` 死链，全仓手写文件行数检查 `0` 超限。
