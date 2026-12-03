# TASK-20261128-003：修复 OAuth2 本地环回回调连接被拒（ERR_CONNECTION_REFUSED）、接入系统代理并校验 Gmail 邮件 Scope

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`c8e08c2`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.6`（`dist/release/v0.0.2-alpha.6/OmniMail-windows-Setup-v0.0.2.alpha.6.exe`，`7.45 MB`，PE `0.0.2.6`，SHA-256：`2b86bff7aaf0e9ed00c543aa162a827692ea54dbb1709e946992e6c34d874795`）

## 1. 根因总结

1. **浏览器报 `127.0.0.1 拒绝连接 (ERR_CONNECTION_REFUSED)`**：`desktop/internal/oauth/flow_runner.go` 在 `/oauth/callback` HTTP Handler 顶部调用了 `defer m.CancelFlow(flowID)`，而 `CancelFlow` 直接调用 `srv.Close()` 强关底层 TCP 连接；Go `net/http` 对 `< 2KB` 的 HTML 响应体默认缓冲在内存 Writer 中直至 Handler 返回后才写出，导致响应尚未刷出即断连，浏览器自动重试已关闭端口触发 `ERR_CONNECTION_REFUSED`。
2. **缺少系统代理感知**：`oauthCfg.Exchange`、`TokenManager.GetValidAccessToken` 与 `mailproto.DialTCP`（连接 `imap.gmail.com:993` / `smtp.gmail.com:465`）此前未读取 Windows Internet Settings 注册表代理（如 `127.0.0.1:10808`），在依赖系统代理访问 Google 的网络下易超时失败。
3. **Gmail 邮件 Scope 漏勾拦截缺失**：若用户在 Google 授权页未勾选 `https://mail.google.com/` 复选框（或 Google Cloud 项目尚未开启 Gmail API），回调仅返回 `openid email profile`，需在回调第一时间明确提示。

## 2. 实际改动摘要

- **OAuth 本地回调优雅排空与 Scope 校验（`desktop/internal/oauth/flow_runner.go`）**：
  - 新增 `writeCallbackPage`（显式写入 `Connection: close` 并调用 `http.Flusher.Flush()`）与 `scheduleGracefulStop`（1.5s 后异步调用 `srv.Shutdown` 优雅停机），支持 `atomic.Bool` 幂等防重入，彻底消除 `ERR_CONNECTION_REFUSED`。
  - 新增 `hasRequiredMailScope`：对未包含 `https://mail.google.com/`（或 Outlook IMAP Scope）的回调直接在网页与客户端双端给出中文操作指引。
- **跨包系统代理与隧道拨号（`desktop/internal/sysproxy/` + `mailproto/tls_dial.go` + `oauth/token_mgr.go`）**：
  - 新增 `sysproxy` 包（`resolve.go`、`resolve_windows.go`、`resolve_other.go`、`tunnel.go`），支持环境变量与 Windows 注册表代理（含 `127.*` / `localhost` 环回自动绕过）、HTTP `CONNECT` 与 `SOCKS5` 隧道拨号及直连平滑回退。
  - `oauthCfg.Exchange`、`TokenManager` 与 `mailproto.DialTCP` 全部接入 `sysproxy`。
- **前端防误取消（`OAuthFlowModal.tsx`）**：增加短防抖与 `finished` 标记，避免 React `StrictMode` 双挂载或收到结果切换弹窗时误取消活跃监听。

## 3. 验证结果

- 新增真实 HTTP 环回回调集成测试 `TestLoopbackCallbackFlushesFullHTMLAndChecksMailScope`（`oauth_test.go`）与代理分流测试 `TestResolveWithSourcesAndBypass`（`sysproxy/resolve_test.go`）。
- `task verify` 与 `GOOS=darwin go vet -tags "production,purego" ./...` 全绿通过，所有源码文件均 `<= 200` 行。
- 本地安装包：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.6` 输出内置 Google OAuth 凭据与 `CN=OmniMail` 签名的安装包。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)。
