# TASK-20261128-004：升级内置法律协议至 V1.1（Google API Limited Use 合规声明 + 双平台加密说明）并打通官网合规外链

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`9c99776`（分支 `feat/sensitive-mail-tiered-guard`）

## 1. 背景与目标

配合 `https://omnimail.aicnos.com/` 官方 Google OAuth 2.0 品牌与 `https://mail.google.com/` 限制级权限（Restricted Scope）提审：
1. 将桌面客户端内置中英文《用户协议》与《隐私政策》同步升级至 `V1.1`（生效日期 `2026-11-28`），补齐双平台原生加密描述（Windows `Windows DPAPI` + macOS `macOS Keychain`）以及第 7 节 `Google API 有限使用合规声明（Limited Use）`（明确遵守 `Google API Services User Data Policy, including the Limited Use requirements`、纯本地桌面端零开发者服务器中转、禁止广告及通用 AI/ML 模型训练边界）。
2. 在法律协议弹窗与「设置 → 关于」卡片补齐官方网站（`https://omnimail.aicnos.com/`）及在线双语协议页（`/privacy`、`/terms`）安全外链入口。

## 2. 实际改动摘要

- **中英文法律文本升级 V1.1**：
  - 更新 `desktop/frontend/src/data/legalDocsZh.ts`（80 行）与 `desktop/frontend/src/i18n/legalDocsEn.ts`（75 行），新增隐私政策第 7 节 Google API Limited Use 合规声明并覆盖 Windows DPAPI / macOS Keychain 双端凭据保护。
- **官方合规外链与双语文案**：
  - 在 `desktop/frontend/src/services/updaterApi.ts`（134 行）导出 `OFFICIAL_WEBSITE_URL`、`OFFICIAL_PRIVACY_URL`、`OFFICIAL_TERMS_URL`；
  - 更新 `desktop/frontend/src/components/onboarding/LegalDocModal.tsx`（93 行）页脚新增「官网在线版 / View Online」外链按钮；
  - 更新 `desktop/frontend/src/components/settings/ShortcutsAndAboutTabs.tsx`（187 行）在「协议、开源与诊断支持」新增「官方网站 / Official Website」按钮；
  - 同步补充 `desktop/frontend/src/i18n/{zh,en}/{onboarding,updater}.ts` 双语词条。
- **自动化测试覆盖**：
  - 新增 `desktop/frontend/src/i18n/legalDocs.test.ts`（35 行）与 `desktop/frontend/spec/legal-doc-modal.spec.tsx`（119 行），更新 `desktop/frontend/tests/legal-docs.test.mjs`（33 行）。

## 3. 验证结果

- `task verify`：Wails v3 绑定、`gofmt`、`prettier --check`、`eslint`、`tsc --noEmit`、Vite 构建、Node 149 项单测、Vitest 3 套件 8 项组件单测、`go vet ./...`、`go test ./...` 与 `desktop/bin/omnimail.exe` 开发构建全部零错误通过。
- 行数红线核验：本次涉及的所有手写源码与测试文件均严格 `<= 200` 行（最高 187 行）。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)。
