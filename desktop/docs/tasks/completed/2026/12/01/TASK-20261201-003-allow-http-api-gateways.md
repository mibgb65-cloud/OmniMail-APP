# TASK-20261201-003: 取消 AI 自定义端点与 Clairic 网关「非本机地址使用 API 密钥必须使用 HTTPS」限制

- **状态**：Completed
- **实现提交**：`18852c57487601aad3c56082a064722656d25d55`（`feat(ai): 取消非本机地址使用 API 密钥与 Clairic 网关强制 HTTPS 限制`）
- **关联 Issue**：[#36](https://github.com/mibgb65-cloud/OmniMail-APP/issues/36)
- **分支 / 工作树**：`fix/allow-http-api-gateways`（独立工作树 `.task/issue-36-http-gateway`，基于 `origin/dev` `cd39c84`，与主工作区 `#17` 完全隔离）
- **关联文档**：[`docs/product/mail-otp.md`](../../../../../product/mail-otp.md)、[`docs/development/TESTING.md`](../../../../../development/TESTING.md)

## 1. 原始需求与根因

- **需求**：取消「非本机地址使用 API 密钥时必须使用 HTTPS」限制，同时放开验证码提取自定义 Clairic 网关的非本机 `http://` 限制，使内网 / 局域网自建大模型网关（如 OneAPI / NewAPI / LiteLLM / vLLM / 自托管 Worker）在携带 API Key / Token 时可正常拉取模型、测试连接与加密保存。
- **原限制位置**：
  - `desktop/internal/ai/provider_config.go` 与 `desktop/internal/config/ai_endpoint.go`（`AiEndpointAllowsKey`）；
  - `desktop/internal/config/otp_settings.go`（`NormalizeOtpEndpoint` 仅放行 `https://` 或回环 `http://`）；
  - 前端 `settings.aiHttpsRequiredHint` 与 `OtpCloudFields.tsx` 占位符。

## 2. 实际改动摘要

1. **后端校验放宽并保持安全边界**：
   - `desktop/internal/ai/provider_config.go`、`desktop/internal/config/ai_endpoint.go`：移除 `AiEndpointAllowsKey` 与非本机 HTTP 携带 API Key 的硬拦截；继续强制锁定官方预设 `https://` 域名、禁止 URL 内嵌账号密码/查询参数/锚点、按完整端点 SHA-256 独立保存 Vault 密钥、禁止 HTTP 客户端跟随重定向，并对非本机回环地址保持出站敏感内容脱敏。
   - `desktop/internal/config/otp_settings.go`：`NormalizeOtpEndpoint` 支持合法 `http://` 与 `https://` 自定义网关并补齐 `1..65535` 端口范围校验，保持 Vault Token 按网关隔离与禁跟随重定向。
2. **前端提示文案与测试、文档同步**：
   - `desktop/frontend/src/i18n/zh/settingsAdvanced.ts`、`en/settingsAdvanced.ts`：将 `aiHttpsRequiredHint` 更新为支持 HTTP / HTTPS（如内网网关）且公网建议使用 HTTPS 的非阻断提示；
   - `desktop/frontend/src/components/settings/ai/OtpCloudFields.tsx`：自定义网关占位符更新为 `http(s)://`；
   - 更新 `ai_endpoint_test.go`、`ai_provider_service_test.go`、`otp_settings_test.go` 及 `docs/product/mail-otp.md`、`docs/development/TESTING.md`。

## 3. 验证结果与未验证事项

- **自动化验证**：所有改动文件均 `<= 200` 行；在 `.task/issue-36-http-gateway` 执行 `task verify` 全绿通过（Wails TS 绑定、`gofmt`、`prettier`、`eslint`、`tsc` + Vite 构建、165 项 Node 单测、17 个 Vitest 测试套件、`go vet`、24 个 Go 测试包及开发版构建）。
- **未验证事项**：未连接真实局域网第三方网关进程做人工 GUI 点选操作（已由 `SaveAiProviderConfig` 与 `NormalizeOtpEndpoint` 局域网 `http://192.168.*` 自动化单测覆盖）。
