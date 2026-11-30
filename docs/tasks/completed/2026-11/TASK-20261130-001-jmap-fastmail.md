# Fastmail 与自定义 JMAP

- 状态：Completed（代码及自动化验收完成；不推送或发布）
- 需求：在不影响 IMAP/SMTP、OAuth、Muse Mail 和 WorkBuddy 的前提下，接入 Fastmail 和通用 JMAP，覆盖连接诊断、增量同步、SSE 降级、附件、离线操作及发信。
- 工作区：独立 `codex/jmap-fastmail` worktree；MCP 已合入后快进到本地 `dev` 的 `2251af8`，不修改主工作区。
- 迁移编号调整：产品需求原定 v8，但 `dev` 已使用 v8/v9 迁移 MCP，故 JMAP 使用 v10；原有迁移顺序和记录保持不变。
- 方案：凭据复用本地凭据盒；HTTP 协议和 Wails/SQLite 解耦。连接时校验 Session 中的能力和每个端点，不把凭据带到跨来源的重定向。同步复用现有入库、会话和事件，SSE 只触发增量拉取，不直接提交状态游标。发信复用原有 MIME 和发件队列。
- 验证计划：用本地 HTTP 模拟 RFC 响应与 SSE，覆盖迁移外键、增量状态、回写、附件和发信；补前端交互测试，执行 `task verify` 及需求指定命令。不使用真实邮箱凭据。
- 视觉范围：依据需求里的亮暗 Token、交互状态和已有组件实现；本地 `.fig` 的画板未做逐像素对照。未连接真实 Fastmail、Stalwart 或 Cyrus 账户。
- 实际实现：新增 Fastmail / 通用 JMAP 接入、四步诊断、证书指纹、SSE 与轮询降级；复用本地入库、全文索引和发件队列，补齐历史回填、附件流式下载、离线操作及发信结果未知保护。
- 验证结果：`task verify` 通过，含全量 Go 单测、`go vet`、开发程序构建；指定 Go 包测试命令通过；`npm run typecheck`、`npm test`（161 个 Node 用例与 24 个 Vitest 用例）和 `npm run build` 均通过。仍有既有 MCP Hook Lint 提示和 Vite 生产 bundle 体积提示，均非验证错误。
- 本地升级包：按要求提交功能代码后打包 Windows Alpha `v0.0.2-alpha.17`，仅供本地覆盖更新。安装包和 `SHA256SUMS.txt` 放到主工作区的 `dist/release/v0.0.2-alpha.17/`，签名和校验结果在打包后补记。
- 关联文档：[产品范围](../../../product/PRD.md) · [架构](../../../architecture/OVERVIEW.md) · [测试](../../../development/TESTING.md)
