# TASK-20261129-003：Outlook IMAP 邮箱会话异常的兼容授权

- 状态：Completed（兼容路径实现及自动化验证完成，真实账号待复测）
- 实现提交：`6b12014`；纳入 [Windows Alpha v0.0.2-alpha.13](TASK-20261129-005-outlook-graph-sending.md)。
- 现象：对齐授权码兑换参数后，Microsoft 仍在 IMAP 登录阶段返回 `NO User is authenticated but not connected.`；旧版同一账号经 Microsoft 浏览器新授权可接入。
- 范围：保留正常自动识别流程；针对该响应提供确认邮箱地址后重新授权的兼容路径。按旧版使用显式邮箱、`login_hint` 与仅邮件权限的 PKCE 授权，并继续通过既有 IMAP/SMTP 核验后才入库。不改服务器预设、不绕过失败的探测、不请求用户令牌。
- 验证：模拟授权页、回调与令牌端点；验证邮箱输入边界、响应分类和界面重试回传；运行 `task verify`。真实账号需要手动复测。

## 交付

- 特定服务端响应不再提示开启 IMAP，失败弹窗允许修改预填的邮箱地址。仅在用户确认后发起新授权；默认自动识别和 Gmail 流程保持不变。
- 后端验证邮箱格式及账户存储长度，使用 `login_hint`、PKCE 与明确的邮件权限完成授权和兑换；仍执行既有 IMAP/SMTP 验证，检查当前空间后才保存。
- `task verify` 通过：154 项 Node 测试、16 项 Vitest 测试、Go 全包测试、静态检查及开发版构建。用户后续复测发现兼容重试仍返回同一 IMAP 响应，诊断结果见 [任务 004](TASK-20261129-004-outlook-imap-command-trace.md)。
- 相关：[架构概览](../../../../../architecture/OVERVIEW.md)。
