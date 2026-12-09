# TASK-20261128-008：修复 Outlook OAuth 回调后右侧状态滞后及个人账户别名/双节点 SMTP 握手失败问题

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`7644117`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.10`（`dist/release/v0.0.2-alpha.10/OmniMail-windows-Setup-v0.0.2.alpha.10.exe`，`7.46 MB`，PE `0.0.2.10`，SHA-256：`02c3cfb2fea66193649d0457f38ea19372d13ba2e1ff00d8ac6a0f9a6aa8f736`）

## 1. 现象与根因定位

1. **浏览器已显示「授权已完成」，但桌面端右侧持续停留「正在等待系统浏览器返回授权结果…」十余秒**：
   - 实际上本地 `localhost:<port>` 已经成功收到回调并完成了 Token 兑换与 IMAP 登录验证（因此第 2 张截图报错信息为「Outlook **收件已通**但 SMTP 发件认证被拒绝」）；
   - 但 `flow_runner.go` 与 `account_oauth.go` 在后台执行四步协议探测（DNS + TLS + IMAP + SMTP）期间未向前端推送任何中间进度事件，导致右侧弹窗一直停留在「等待授权」文案，让用户误以为客户端未收到回调。
2. **Outlook 收件 IMAP 已通，但第 4 步 SMTP 握手失败并掩盖真实原因**：
   - `parseIDTokenClaims` 原先固定按 `email -> preferred_username -> upn` 顺序读取：若微软个人账户（`MsaArtifacts`，`tid = 9188040d-6c67-4c5b-b112-36a304b66dad`）绑定了第三方联系邮箱（如 `@qq.com` / `@gmail.com`）而登录别名为 `@outlook.com`，或组织账户显示别名与 `preferred_username`（UPN）不一致，误取 `email` 会导致 SMTP `XOAUTH2` 用户与发件主机分流同时错误；
   - 若用户登录的是主别名本身就是第三方邮箱（如 `@qq.com`）且未添加 `@outlook.com` 别名的微软个人账户（EASI 账户），微软允许其登录 IMAP 影子邮箱但禁止其通过 SMTP 发信；
   - 部分跨区域迁移的 Outlook 邮箱在 `smtp-mail.outlook.com:587` 与 `smtp.office365.com:587` 间存在集群差异，且原 `probeCtx` 仅 20 秒总预算，`smtpAuthAdvice` 也未区分网络超时、`535 5.7.139` 与第三方别名限制。

## 2. 实际改动摘要

- **本地回调即时状态同步（`events.go`、`flow_runner.go`、`account_oauth.go`、`useOAuthFlowSession.ts`、`OAuthStatusColumn.tsx`、`OAuthFlowModal.tsx`）**：
  - 新增 `omnimail:account:oauth-progress` 事件：浏览器重定向命中 `localhost` 瞬间即推送 `exchanging` -> `verifying`（附带识别到的邮箱地址），右侧面板立即切换为「已收到浏览器授权，正在验证收发服务…」，第 2 步变为「已授权」，第 3 步变为「验证中…」。
- **微软 ID Token 智能解析与跨服务商防覆盖（`desktop/internal/oauth/id_token.go`、`accounts/oauth_upsert.go`）**：
  - 识别微软个人租户 `tid = 9188040d-6c67-4c5b-b112-36a304b66dad`：个人版优先提取 `@outlook.*` / `@hotmail.*` / `@live.*` / `@msn.com` / `@windowslive.com` 地址，组织版优先取 `preferred_username`（UPN）；`UpsertOAuthAccount` 阻止跨服务商覆盖已接入同名邮箱。
- **双节点 SMTP 自动回退、STARTTLS 期限与精准中文诊断（`account_oauth_outlook.go`、`provider_resolve.go`、`smtp_connect.go`、`sasl_ext.go`、`conn_test_probe.go`）**：
  - 探测超时提升至 `45s`；当 Outlook IMAP 已通而首选 SMTP 失败时，自动尝试另一组微软官方 SMTP 节点（`smtp-mail.outlook.com` <-> `smtp.office365.com`）；
  - 若均未通过，明确展示识别到的邮箱地址、脱敏服务端响应码（含 `XOAUTH2` challenge），并对绑定第三方邮箱的微软个人账户给出前往 `account.live.com/names/manage` 添加 `@outlook.com` 主别名的精确操作指引。

## 3. 验证结果

- 新增与更新单测：`oauth_outlook_test.go`、`account_oauth_outlook_test.go`、`accounts_test.go`、`spec/oauth-flow-modal.spec.tsx`。
- `task verify` 与 `pnpm --dir desktop/frontend build` 全绿通过（153 项 Node 单测 + 11 项 Vitest 组件单测 + Go 全包单测），全部手写文件均 `<= 200` 行。
- 本地安装包：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.10` 生成内置官方 Google / Outlook OAuth 默认凭据并完成 `CN=OmniMail` 代码签名的安装包。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。
