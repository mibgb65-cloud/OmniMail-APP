# TASK-20261204-001：账户专用代理、账密鉴权与外链图片受控转发（#64）

- 状态：Completed（本地 Alpha 30 交付并推送 PR 合入 `dev`）
- 需求：[GitHub Issue #64](https://github.com/mibgb65-cloud/OmniMail-APP/issues/64)
- 范围：桌面端（`desktop/`）IMAP/SMTP、OAuth2、JMAP 邮箱账户代理路由、加密代理鉴权、OAuth 唤起预检、邮件与对话外链图片受控转发、以及账户添加与设置交互修复；不含外部浏览器自身网络栈、Muse Mail、WorkBuddy 及应用级 AI/更新器路由。

## 初版缺陷与根因

- 初版仅支持 `inherit` / `custom` 且禁填账密，缺少单账户 `off`（强制直连绕过全局代理）及静态代理常用的 `用户名 + 密码` 鉴权；数据库迁移版本号与 `origin/dev` SQLite v17 冲突。
- 后端存在 `accountRoutes` 持锁查库与关连接引发连接池死锁、HTTP 明文请求被强制发送 `CONNECT :80`、Outlook 备用 SMTP 节点绕过代理、OAuth 邮箱提示剥离 OIDC Scope / 阻断无预设邮箱的新增授权 / 重授权丢弃代理、`Route.Revoke()` 误判 `ERR_DELIVERY_UNCONFIRMED` 永久失败、全量历史同步与重连竞态、以及保存代理后未唤醒待发队列等问题。
- 阅读器与对话视图还原外链图片与 CSS 背景图时直接由 WebView 请求公网，绕过账户代理暴露本机 IP。
- 前端添加弹窗代理折叠块破坏双栏布局与 `<details>` 受控状态、`OAuthFlowModal` 缺少启动前代理/邮箱输入与重授权闭环、`AccountProxyCard` 宽度塌缩且状态未同步、顶栏同步浮层与发件横幅泄漏原始错误码且错误跳转全局代理。

## 实际改动

1. **存储、凭据盒与脱敏（SQLite v18 + `secrets.vault`）**：`account_proxies` 升级为 `v18`（兼容本地旧版 `v17` 测试表平滑升级），支持 `mode`（`inherit` / `custom` / `off`）、`protocol`（`http` / `https` / `socks5`）、`address`、`username`；代理密码独立加密存入 `account:<id>:proxy_pass`，支持复用已有账户代理密文并在回滚/删号时清理；`RedactSensitive` 补充 `Proxy-Authorization` 与 URL userinfo 脱敏。
2. **拨号、协议与后台同步/发件修复**：`sysproxy` 支持三态路由、HTTP Basic 与 SOCKS5 账密鉴权及 `407`/鉴权失败归类（`ERR_PROXY_UNREACHABLE`），专用代理断连严格失败且零直连回退；`accountRoutes` 改为代数跟踪无锁 I/O 消除死锁，工作区代理变更仅精准撤销并重连 `inherit` 账户；修复 `SyncManager` 全量历史同步重连竞态、`Outbox` 0 字节撤销不误标永久失败及 `WakeAccount` 立即重投；新增 `TestProxyDraft` 草稿探测并修复存量 OAuth/Graph/Gmail API 账户连接诊断。
3. **OAuth 预检与受控外链图片网关**：OAuth 拉起系统浏览器前执行专用代理握手预检，分离 `LoginHint` 与 `ConfirmedMailbox` 保留 Outlook OIDC Scope，修复 Outlook 备用 SMTP 节点走账户代理及 `TokenManager` 按代理缓存键隔离刷新；新增 `/omnimail-remote-image/` 流式网关，对已解锁会话下允许显示图片的邮件 `<img data-omnimail-src>`、`data-omnimail-bg` 与 CSS `omnimail-css-url` 经所属账户代理受控拉取（明文 `http://` 走标准 `ProxyURL` 避免 `CONNECT :80` 403，阻断内网/环回 IP 与重定向 SSRF，禁 SVG/HTML 并剥离敏感请求头）。
4. **前端交互、阅读器与双语闭环**：统一三态代理选择器、账密输入、`protocol://user:pass@host:port`（含 `socks5h://`）粘贴解析与已有账户快捷复用；调整添加向导与 `OAuthFlowModal` 预启动布局及重授权闭环；补齐阅读器、对话气泡与灯箱对 `/omnimail-remote-image/` 的还原，统一侧栏、账户详情、顶栏同步浮层与发件队列横幅的 `zh-CN` / `en-US` 文案及精准深链定位；全部手写源码文件拆分控制在 200 行以内。

## 验证结果

- 自动化测试：新增与更新 `desktop/remote_image_stream_test.go`、`desktop/internal/accounts/proxy_test.go`、`desktop/internal/sysproxy/account_test.go`、`desktop/services/account_oauth_proxy_test.go`、`desktop/internal/search/detail_images_test.go`、`desktop/internal/chatview/paging_test.go`、`desktop/internal/mailrepair/repair_test.go`、`desktop/frontend/spec/account-proxy.spec.tsx`、`desktop/frontend/spec/outlook-mailbox-confirm.spec.tsx`。
- 质量门禁：`task verify` 全量通过（`wails3 generate bindings`、`gofmt`、`prettier`、`eslint` 0 错误、`tsc` + `vite build`、Node 单测与 Vitest 套件、`go vet ./...`、`go test ./...`、`go build`），且所有改动源码文件均 `<= 200` 行、无 UTF-8 BOM。

## 未验证事项

- 自动化测试基于本地真实 TCP/HTTP/SOCKS5 代理桩与服务桩完成，未在自动化环境中联调真实第三方公网邮箱（Gmail / Outlook 线上端点）及宿主外部系统浏览器授权页面。

## 本地 Alpha 交付

- 安装包对应功能实现提交 `477050558ef83ab4ad23b6854148b3184ce7386f`（`feat(network): 支持账户专用代理、账密鉴权与受控外链图片转发（#64）`）。`task package:windows:alpha VERSION=v0.0.2-alpha.30` 构建通过。
- 产物：`dist/release/v0.0.2-alpha.30/OmniMail-windows-Setup-v0.0.2.alpha.30.exe`（8,623,440 字节 / 8.22 MB），PE 数字版本 `0.0.2.30`。
- 独立计算的 SHA-256 与同目录 `SHA256SUMS.txt` 一致：`d97cf4976fa59f981d60fe8896d25cff4728b130b47016c60bbee9c58f249700`；签名沿用本机 `CN=OmniMail` 自签名证书（未修改系统信任存储）。
- 未替换既有 Alpha 安装包、未打标签或创建线上发布；已按要求推送分支并通过 PR 合入 `dev`。运行该安装包即可完成本地覆盖更新并实机验证添加向导代理折叠区、账户详情三态代理/账密鉴权及受控外链图片网关。

## 关联文档

- [产品范围](../../../../../product/PRD.md) · [架构概览](../../../../../architecture/OVERVIEW.md) · [当前状态](../../../../../plans/CURRENT.md)
