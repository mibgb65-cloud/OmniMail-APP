# TASK-20261128-002：打通官方安装包 Google OAuth2（Client ID / Client Secret）编译期注入与 GitHub Secrets 闭环

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`02829ac`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.5`（`dist/release/v0.0.2-alpha.5/OmniMail-windows-Setup-v0.0.2.alpha.5.exe`，`7.44 MB`，PE `0.0.2.5`，SHA-256：`5a14297c361ccfed4117e12c78ec3be9c18fffb7377a29b83a702727f5246750`）

## 1. 背景与安全设计

- Google Cloud Desktop 类型 OAuth2 客户端在授权码换取 Token（`oauthCfg.Exchange`）与后续 `RefreshToken` 自动续期时需同时提供配对的 `ClientID` 与 `ClientSecret`。
- 按 `AGENTS.md` 安全协作准则，任何凭据绝不硬编码入 Git 源码或文档：源码变量默认留空，线上发布通过 GitHub Actions Secrets 编译期 `-ldflags -X` 注入，本地打包通过被 `.gitignore` 忽略的 `.env.oauth.local` 注入。

## 2. 实际改动摘要

- **Go OAuth2 凭据配对（`desktop/internal/oauth/pkce_flow.go`）**：
  - 新增 `googleClientSecret` 与 `resolveGoogleClientSecret(activeClientID)`：仅当当前生效的 `ClientID` 严格匹配内置 `googleClientID`（或环境变量 `OMNIMAIL_GOOGLE_CLIENT_ID`）时才附带对应 `ClientSecret`，确保用户自定义第三方 `ClientID` 不会误带官方密钥。
  - 新增单元测试 `TestGoogleClientSecretPairsOnlyWithMatchingBuiltInOrEnvClientID`（`oauth_test.go`）。
- **双平台打包与 GitHub Actions 接入**：
  - 更新 `desktop/build/windows/package-windows.ps1` 与 `desktop/build/darwin/package-darwin.sh`：自动读取环境变量或未入库的 `.env.oauth.local`，将 `GOOGLE_OAUTH_CLIENT_ID`、`GOOGLE_OAUTH_CLIENT_SECRET`、`OUTLOOK_OAUTH_CLIENT_ID` 注入 `-ldflags`（全程不向构建日志输出凭据）。
  - 更新 `.github/workflows/release.yml`：在 `build-windows` 与 `build-macos` 作业挂载对应 GitHub Actions Secrets。
  - 通过 `gh secret set` 将 `GOOGLE_OAUTH_CLIENT_ID` 与 `GOOGLE_OAUTH_CLIENT_SECRET` 录入远端仓库 `mibgb65-cloud/OmniMail-APP`，并生成本地免入库 `.env.oauth.local`。

## 3. 验证结果

- `git check-ignore -v .env.oauth.local`：确认命中 `.gitignore` 忽略规则，暂存区与提交差异零敏感信息泄露。
- `gh secret list -R mibgb65-cloud/OmniMail-APP`：确认 `GOOGLE_OAUTH_CLIENT_ID` 与 `GOOGLE_OAUTH_CLIENT_SECRET` 已就绪。
- `task verify`：全量格式、Lint、TypeScript、前后端单测与构建全绿通过，单文件均 `<= 200` 行。
- 本地安装包：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.5` 生成内置 Google OAuth 凭据并签入 `CN=OmniMail` 证书的安装包。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)。
