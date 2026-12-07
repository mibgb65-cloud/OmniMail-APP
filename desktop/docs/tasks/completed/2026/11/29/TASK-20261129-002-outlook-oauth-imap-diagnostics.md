# TASK-20261129-002：对齐 Outlook 授权码兑换并显示 IMAP 失败响应

- 状态：Completed（实现与自动化验证完成，真实账号待复测）
- 实现提交：`6b12014`；纳入 [Windows Alpha v0.0.2-alpha.13](TASK-20261129-005-outlook-graph-sending.md)。
- 需求：同一个 Outlook 账户已开启 IMAP，旧版可经 Microsoft 浏览器授权登录，新版卡在 IMAP 核验。
- 现状：旧版兑换授权码时显式指定邮件权限；新版没有显式传递 `scope`。四步报告已有错误详情，但通用排查建议会盖住详情。
- 方案：Outlook 兑换时显式指定已请求的权限，保留现有账号识别；在失败步骤独立展示安全的协议响应，提示 IMAP 开关只是可能原因。保持 Gmail 授权不变，不放宽核验或修改邮箱设置。
- 验证：模拟令牌端点验证请求参数及身份识别；测试脱敏和失败步骤回显；运行 `task verify`。真实 Outlook 复测需用户重新授权。

## 交付与验证

- Outlook 令牌请求复用授权页的 `scope`，保留 OpenID 身份识别与 PKCE；未更改 Gmail 请求。OAuth 会话清理逻辑移至独立文件，行为不变。
- IMAP 失败步骤单独展示脱敏和限长后的诊断详情；测试覆盖明文及编码后的凭据不泄漏、控制字符和长度限制，以及 IMAP 失败后 SMTP 仍为待验证。
- `task verify` 通过：格式、Lint、类型检查、前端构建、154 项 Node 测试、15 项 Vitest 测试、Go vet、Go 全包测试与开发版构建。
- 本轮未使用真实账号复测；后续现场复测、定位及 Alpha 交付见关联任务。
- 相关：[架构概览](../../../../../architecture/OVERVIEW.md)、[构建指南](../../../../../development/BUILD.md)。
