# TASK-20261128-006：Outlook / Microsoft 365 OAuth2 PKCE 浏览器授权、个人/组织域 SMTP 分流与自动续期全链路适配

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`5453835`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.7`（`dist/release/v0.0.2-alpha.7/OmniMail-windows-Setup-v0.0.2.alpha.7.exe`，`7.46 MB`，PE `0.0.2.7`，SHA-256：`5ad142eb3d1012d4b81c2ced7cc339bc8ef141ad6026e834fe4e2ce4de99bfa3`）

## 1. 背景与安全约束

1. **零敏感信息红线**：任何真实 OAuth Client ID、Client Secret、Refresh Token 或测试凭据均不得出现在源码、注释、测试或文档中；Outlook 严格采用 Microsoft Entra **公开桌面客户端（Public Client）+ PKCE (`S256`)**，不配置也不发送 Client Secret。
2. **安全注入渠道**：GitHub Actions Release 通过仓库 Secret `OUTLOOK_OAUTH_CLIENT_ID` 注入 `-ldflags`；本地开发/构建通过 `.gitignore` 忽略的根目录 `.env.oauth.local`（`OUTLOOK_OAUTH_CLIENT_ID` / `OMNIMAIL_OUTLOOK_CLIENT_ID`）或环境变量注入，也可由用户在「设置 → 邮箱账户」中填写自建 BYO Client ID。

## 2. 交付改动摘要

1. **构建与本地开发 Client ID 注入（`Taskfile.yml`、`desktop/build/darwin/package-darwin.sh`、`desktop/internal/oauth/dotenv_local.go`、`desktop/main.go`）**
   - `package-darwin.sh` 改为与 `package-windows.ps1` 一致的 `KEY=VALUE` 安全解析，不覆盖已有 CI 环境变量，并通过 `-X omnimail/internal/oauth.outlookClientID` 注入。
   - `Taskfile.yml` 引入 `dotenv: ['.env.oauth.local']` 并在 `go:build` 中静默注入 `-ldflags`；`main.go` 启动时调用 `oauth.LoadLocalOAuthEnv()` 支持 `wails3 dev` 按需读取未入库的 `.env.oauth.local`。
2. **Outlook 回调 URI、授权参数与兑换后权限校验（`desktop/internal/oauth/pkce_flow.go`、`flow_runner.go`、`flow_validate.go`）**
   - Gmail 保持 `http://127.0.0.1:<port>/oauth/callback` 不变；Outlook 监听 `127.0.0.1:0` IPv4 环回，使用 `redirect_uri=http://localhost:<port>` 与根路由 `/`，并在单次消费 CAS 前严格校验 `GET` 方法、精确路径 `/` 与 `Host == localhost:<port>`，同时采用 `subtle.ConstantTimeCompare` 比对 `state`。
   - Outlook 授权端点使用 `https://login.microsoftonline.com/common/oauth2/v2.0/`，请求 `offline_access`、`IMAP.AccessAsUser.All`、`SMTP.Send`、`openid`、`email`、`profile`，携带 `response_mode=query`、`prompt=select_account` 与 PKCE `S256`（不传 Google 专有的 `access_type` 或 `prompt=consent`）。
   - 在 `Exchange` 完成后校验 `RefreshToken` 非空以及返回 `scope` 中包含 `IMAP.AccessAsUser.All` 与 `SMTP.Send`，并修复此前 Outlook 权限缺失误提示 Gmail 文案的问题。
3. **令牌自动续期、轮换写回与失效错误码映射（`desktop/internal/oauth/token_mgr.go`）**
   - 保留 `StoredToken.ClientID` 优先参与续期；将微软返回的 `invalid_grant`、`interaction_required`、`consent_required`、`login_required` 映射为 `apperr.CodeAuthExpired`；将轮换后的 `RefreshToken` 与 `Scope` 原子写回 DPAPI `secrets.vault`。
4. **个人域与 Microsoft 365 组织域 SMTP 分流及既有账户无冲突重授权（`desktop/internal/mailproto/providers.go`、`provider_resolve.go`、`conn_test_probe.go`、`desktop/internal/accounts/oauth_upsert.go`、`repo_write.go`、`desktop/services/account_oauth.go`、`desktop/internal/outbox/deliver_helpers.go`）**
   - IMAP 统一走 `outlook.office365.com:993`（SSL/TLS + SASL XOAUTH2）；个人域（`@outlook.*`、`@hotmail.*`、`@live.*`、`@msn.com`）SMTP 自动路由至 `smtp-mail.outlook.com:587`（STARTTLS + SASL XOAUTH2），组织域默认路由至 `smtp.office365.com:587`，认证模式为 `oauth` 时绝不回退 `PLAIN`/`LOGIN`。
   - 新增 `accounts.UpsertOAuthAccount`：同一邮箱（如 `auth-expired` 状态）重新完成 OAuth 授权时原地更新令牌、端点与 `connected` 状态并重启同步协程，普通 `Create` 则拦截重复邮箱添加；补充 `SMTP.Send` 与组织 `Authenticated SMTP`（`5.7.139`）中文可操作诊断提示。
5. **前端接入体验与自建 Client ID 设置卡片（`providersPrimary.ts`、`providerCatalogEnPrimary.ts`、`OAuthFlowModal.tsx`、`OAuthStatusColumn.tsx`、`OAuthClientIdCard.tsx`、`AccountsTab.tsx` 及中英文词条）**
   - Outlook 预设与 OAuth 弹窗主推浏览器 PKCE OAuth 2.0，移除个人版已淘汰的应用密码引导，新增一键跳转「设置 → 邮箱账户」填写自建 Microsoft Entra Public Client ID（及 Google Client ID）的配置卡片，并为 `auth-expired` OAuth 账户提供快捷「重新授权 OAuth」按钮。

## 3. 验证记录

- 新增单测：`desktop/internal/oauth/oauth_outlook_test.go`、`desktop/internal/oauth/token_mgr_test.go`、`desktop/internal/mailproto/providers_test.go`、`desktop/internal/accounts/accounts_test.go`（全部基于本地 `httptest` 与虚构占位 Client ID）。
- 执行 `task verify`：Wails v3 强类型绑定生成、`gofmt`、`prettier`、`eslint`、`tsc --noEmit`、Vite 构建、153 项 Node 单测、4 组 10 项 Vitest 组件单测、`go vet ./...`、`go test ./...` 与 `go build` 全绿通过；全部手写源码文件均 `<= 200` 行，且 `git diff` 零真实敏感凭据。
- 本地安装包：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.7` 生成并完成 `CN=OmniMail` 代码签名。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。
