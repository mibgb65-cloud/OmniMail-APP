# 自动化与自启重启可靠性检查及修复

- 状态为 Completed，日期为 2026-12-29，改动尚未提交。
- 原始需求为检查全部自动化操作能否在 Omni AI 和 Codex 中正常使用，开机自启与重启软件后能否继续正常运行，并确保所有自动化只在 OmniMail 客户端内配置和执行，不在 Codex 客户端设置定时任务。

## 检查结论

- 自动化在 Omni AI 与 Codex 间共用同一套任务、工作流、事件、调度、派发、恢复与本地操作。Omni 对话与 Codex 对话都通过 `read_automations` / `configure_automation` 生成待确认提案，确认后在 OmniMail 设置页启用；外部 MCP 只能提交待确认提案或运行已绑定任务。
- Codex 会话的系统提示要求自动化使用 OmniMail 的配置工具；Codex 后台租约与 Omni 后台会话都禁止修改自动化或调用界面工具，且 Codex 子进程禁用了 shell、apps、plugins、browser、computer use 与 hooks。实机只读核对本机 `.codex/automations` 为空，未在 Codex 侧创建定时任务。
- 开机自启通过 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 的 `OmniMail` 值登记 `--autostart`，静默托盘时追加 `--silent-tray`。启动时 `InitStartup` 打开无 PIN 的活跃工作空间并触发 `OnSessionOpened`，自动化循环先恢复中断运行，再补跑休眠或关机期间错过的计划，每轮最多补一次。
- 实机只读核对：注册表自启命令为 `OmniMail.exe --autostart --silent-tray`，`preferences.json` 中 `launchAtStartup`、`silentStartToTray`、`closeToTray` 均为开启；现有工作空间任务及运行记录状态正常。未读取或输出邮件正文、账号凭据等敏感数据。
- 按设计边界：Omni AI 后台任务只读取触发时固定的资料并生成回复预览，不能检索整个邮箱或修改自动化；Codex 后台任务可通过 MCP 只读检索授权数据，但同样不能改自动化或控制界面。需要确认的 Omni 步骤会挂起并在客户端会话中继续。

## 发现与修复

- **暂停 Omni AI 任务后“立即运行”失败**：前端不回传仅后端使用的模型目标与共享版本，原保存逻辑用空值覆盖 `omni_automation_settings`，后台启动时因模型绑定不一致被拒绝。[自动化存储](../../../../../../internal/automation/store.go)改为在未提供新目标时保留已有绑定，并补充存储层与 Omni 服务回归测试。
- **静默自启重复实例唤醒主窗口**：第二个带 `--autostart` / `--silent-tray` 的进程转发参数后，原实例会弹出窗口。[单实例启动](../../../../../../instance_startup.go)忽略静默自启触发的唤醒，并补充启动参数测试。
- **应用内重启存在单实例竞态**：旧进程尚未退出时新进程先启动，会因单实例锁被占用而转发参数后退出，导致重启后没有实例。[应用内重启](../../../../../../desktop_service.go)改为以 `--restart-wait=<pid>` 启动新进程；[启动入口](../../../../../../main.go)与[重启等待](../../../../../../restart_wait.go)使新进程在初始化单实例与前台权限转发前等待旧进程退出，Windows 使用进程句柄等待，其他平台轮询进程状态。

## 验证

- 新增并通过：`TestPausedOmniTaskKeepsModelBinding`、`TestPausedOmniAutomationRunsNow`、`TestTakeRestartWait`、`TestWindowGeometryAndLaunchFlags`。
- `go test ./... -count=1`、`go vet ./...`、`go build ./...` 与 `gofmt -l .` 均通过；改动与新增手写文件均不超过 200 行。
- 根目录 `task verify` 在 `setup` 阶段因 Corepack 仍调用 pnpm 11.25.0、与项目要求的 12.6.0 不一致而退出（与上次任务记录的环境问题一致）。随后在 `desktop/frontend` 使用项目 pnpm 12.6.0 逐项执行等价检查：Prettier、ESLint、TypeScript、Vite 开发构建与前端全量测试均通过（129 个测试文件、334 项测试）。
- 未执行实际重启电脑、未在运行中的桌面应用内点击应用内重启或修改用户数据；未创建 Git 提交。
