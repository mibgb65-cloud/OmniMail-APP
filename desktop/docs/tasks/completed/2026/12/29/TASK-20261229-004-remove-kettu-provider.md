# 移除 Kettu AI 渠道

- 状态为 Completed，日期为 2026-12-29，改动尚未提交。
- 原始需求为移除首次配置「点亮 AI」中的 Kettu 渠道；Kettu 不是网关接入，此前误将其作为本地网关预设加入。

## 范围

- 前端：渠道列表、提示文案、模型图标映射与样式、中英文 i18n 文案，以及 Kettu 图标资源和来源记录。
- 后端：AI 端点注册表中的 `kettu` 条目及对应测试枚举。
- 文档：`desktop/docs/product/PRD.md` 中的渠道列举。
- 不改动已完成任务记录等历史文档，也不改动 `.oil-ui` 等本地临时产物。

## 实现

- `providerOptions.ts` 移除 `kettu` 渠道预设与 `providerHint` 的 `kettuHint` 分支。
- `AiModelIcon.tsx` 移除 `kettu.png` 引用与 `logos` 映射，`ai-provider-settings.css` 移除对应圆角样式。
- 中英文 `onboarding.ts` 移除 `kettuHint` 文案。
- 删除 `desktop/frontend/src/assets/ai-models/kettu.png` 与 `LICENSE-kettu.txt`，并从 `ATTRIBUTION.md` 移除 Kettu 图标来源记录。
- 后端 `ai_endpoint.go` 移除 `kettu` 端点条目，`ai_endpoint_test.go` 同步移除测试枚举。
- `desktop/docs/product/PRD.md` 移除本地网关渠道列举中的 Kettu。

## 验证

- 在 Node 22.19.0 + pnpm 12.6.0 下执行 `task verify` 退出码为 0：Prettier、ESLint、TypeScript 检查与前端开发构建通过，Vitest 129 个测试文件、334 项测试通过，`go vet ./...`、`go test ./...` 与 `go build` 通过。
- 重新构建后的 `desktop/frontend/dist` 不再包含 Kettu 图标；全仓检索仅剩已完成任务记录等历史文档与本地 `.oil-ui` 临时产物。
- 未启动桌面应用，未执行 release 构建，未创建 Git 提交。
