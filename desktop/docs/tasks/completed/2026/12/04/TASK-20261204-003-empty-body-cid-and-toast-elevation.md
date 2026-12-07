# TASK-20261204-003：修复带 Content-ID 的邮件空正文解析与 Windows 提权态通知跳转失效

- 状态：Completed（代码已提交至 `fix/empty-body-cid-and-toast-elevation`，本地 Alpha 32 安装包已构建；未推送或线上发版）
- 原始需求：
  1. 部分邮件（如阿里云、Mailjet 等）在列表中无摘要、正文区显示「（此邮件无正文内容）」。
  2. 安装 Alpha 31 后点击 Windows 右下角系统通知仍未能自动唤起 OmniMail 并跳转到对应邮件。
- 范围：桌面端（`desktop/`）MIME 正文解析与存量空正文自动修复、Windows NSIS 安装完成降权启动、进程 AppUserModelID 绑定、UIPI 跨权限 `WM_COPYDATA` 放行与 COM `--toast-com-activator` 轻量中继。

## 实测根因

### 1. 邮件正文显示「（此邮件无正文内容）」

- 实测分析本地 `mail.db` 中 350 封空正文邮件（抽样 50 封 100% 命中同一根因）：Alibaba Cloud、Mailjet 等发信平台会为每个 MIME 分段附加 `Content-ID: <uuid>`，包括主 `text/plain` 与 `text/html` 正文。
- `desktop/internal/mailproto/mime_parser.go` 与 `mime_helpers.go` 原逻辑以 `ctLower == "text/plain" && cid == ""` 和 `ctLower == "text/html" && cid == ""` 判定正文，导致带 `Content-ID` 的主正文被丢弃并被误归类为 `is_inline=1` 附件。

### 2. Windows Alpha 31 点击通知仍未跳转

- 实测进程令牌与 Windows System 事件日志定位完整故障链：
  1. `desktop/build/windows/installer/omnimail.nsi` 启用 `MULTIUSER_EXECUTIONLEVEL Highest`，但完成页 `MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"` 直接由提权安装器拉起 `OmniMail.exe`，导致实机主进程运行在 **管理员提权态（`TokenElevation=1` / High Integrity）**。
  2. Windows 通知中心运行在 **普通用户态（Medium Integrity）**，COM 按完整性级别隔离，无法连接到提权主进程的 `CoRegisterClassObject`；系统遂按 `LocalServer32` 拉起普通权限 `"OmniMail.exe" --toast-com-activator`，但后者立即命中 Wails 单实例锁退出，导致 DCOM 120 秒超时（Event ID 10010：`The server {7E5A9B4C-2D18-4F6E-9A31-5C8B7D4E2F10} did not register with DCOM within the required timeout.`）。
  3. 同时主实例的单实例消息窗口未放行 UIPI `WM_COPYDATA`，导致普通权限进程无法向提权主进程转发激活意图。

## 实际改动

- **MIME 正文解析与存量空正文自动修复**：
  - `desktop/internal/mailproto/mime_parser.go`、`mime_helpers.go`：允许不带 `filename`/`name` 的内联 `text/plain`、`text/html`（及缺省空 `Content-Type`）即使携带 `Content-ID` 也作为邮件正文提取；具名内联文本附件仍保留在附件列表。
  - 新增 `desktop/internal/mailrepair/repair_empty_body.go` 并升级 `desktop/internal/mailrepair/repair.go` 的 `MigrationVersion` 至 `7`：自动从本地 CAS `.eml.zst` 批量恢复存量空正文邮件的正文、`snippet`、`has_remote_images`、`messages_fts` 索引，并清理早期误存的 `text/plain`/`text/html` 内联附件记录（同时由 SQLite 触发器自动失效旧对话摘要缓存）。
- **Windows 通知提权隔离治理与跨权限中继**：
  - `desktop/build/windows/installer/omnimail.nsi`：完成页改用 `MUI_FINISHPAGE_RUN_FUNCTION LaunchOmniMailAsUser`，与静默更新重拉统一通过 `"$WINDIR\explorer.exe" "$INSTDIR\${APP_EXE}"` 降权以普通用户权限启动。
  - `desktop/notify_windows.go`：启动时调用 `shell32.dll!SetCurrentProcessExplicitAppUserModelID("OmniMail")` 显式绑定进程 AUMID。
  - `desktop/instance_windows.go`、`instance_other.go`、`main.go`：主实例创建后对自身单实例消息窗口调用 `ChangeWindowMessageFilterEx(hwnd, WM_COPYDATA, MSGFLT_ALLOW, nil)` 放行跨完整性级别转发。
  - 新增 `desktop/notify_relay_windows.go`：当进程以 `--toast-com-activator` 被 DCOM 拉起且主实例已在运行时，注册临时 COM 激活器接收 `INotificationActivationCallback::Activate(invokedArgs)`，通过 `WM_COPYDATA` 转发 `--toast-activation <invokedArgs>` 给主实例并移交前台权限后立即退出（8 秒防悬挂超时），确保即使手动以管理员运行也能点击通知唤醒跳转。
- **测试与文档**：
  - 新增 `desktop/internal/mailproto/mime_cid_body_test.go`、`desktop/internal/mailrepair/repair_empty_body_test.go`，更新 `desktop/notify_windows_test.go`。
  - 同步更新 [架构概览](../../../../../architecture/OVERVIEW.md) 与 [当前状态](../../../../../plans/CURRENT.md)。

## 验证结果

- `task verify` 全量通过：Wails 绑定生成、`gofmt`、`prettier`、`eslint`（0 错误）、`tsc`、`vite build`、172 个 Node 用例、37 个文件 76 个 Vitest 用例、`go vet ./...`、全量 `go test ./...` 与 Windows 开发构建均通过。
- 跨平台编译通过：`GOOS=darwin GOARCH=arm64 go build -tags=purego` 与 `GOOS=linux GOARCH=amd64 go build -tags=purego,gtk3`。
- 所有改动 Go 源码文件均 `<= 200` 行。

## 未验证事项

- 未启动 GUI；安装覆盖后的普通权限启动、右下角通知点击唤醒跳转及存量 350 封空正文邮件首次打开自动恢复需由用户安装 Alpha 32 实机复核。

## 本地 Alpha 交付

- 实现分支与提交：`fix/empty-body-cid-and-toast-elevation`（`a190417a1e2f192fe383597a9993833248706124`，`fix(desktop): 修复带 Content-ID 邮件空正文解析与 Windows 提权态通知跳转失效`）。
- 打包命令：`task package:windows:alpha VERSION=v0.0.2-alpha.32` 构建通过（基于 `dev` 最新基线，含日历中心）。
- 产物：`dist/release/v0.0.2-alpha.32/OmniMail-windows-Setup-v0.0.2.alpha.32.exe`（8,738,560 字节 / 8.33 MB），产品版本 `v0.0.2-alpha.32`，PE 数字版本 `0.0.2.32`。
- 校验摘要：独立计算 SHA-256 与同目录 `SHA256SUMS.txt` 一致：`9e52702948cc6b9f2bfd57d4c34cd477b0b83a4b4aff61d227bce87b9df8f5df`。
- 签名：沿用本机 `CN=OmniMail` 自签名证书（指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`），未运行安装程序、未推送远端或打标签。

## 关联文档

- [架构概览](../../../../../architecture/OVERVIEW.md) · [当前状态](../../../../../plans/CURRENT.md)
