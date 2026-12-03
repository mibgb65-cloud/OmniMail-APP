# TASK-20261129-005：Outlook SMTP 被禁用时改用 Graph 发件

- 状态：Completed（实现和自动化验证通过，微软真实发件待复测）
- 实现提交：`6b12014`。
- 本地包：`v0.0.2-alpha.13`；打包基线 `d41cd4a`；输出 `dist/release/v0.0.2-alpha.13/OmniMail-windows-Setup-v0.0.2.alpha.13.exe`（7,867,336 字节，PE `0.0.2.13`）。
- SHA-256：`51d0d709f5aef8dc49d53f4642e687c568978f3b2e504e18e0897d355b415077`；与同目录 `SHA256SUMS.txt` 一致。
- 现象：新测试邮箱的 Outlook IMAP 已认证并列出远端文件夹，SMTP 返回 `535 5.7.139`；当前任一步失败都会阻止账号保存。Kojoo Mail 从同一邮箱同步成功，其 Outlook 发信走 Graph，不受这一步 SMTP 验证影响。
- 范围：Outlook 浏览器授权增加委托 `Mail.Send`，Exchange 令牌与 Graph 令牌分开。SMTP 成功时维持原路径；两节点都不可用且确认 SMTP 认证被禁用时验证 Graph，Graph 也不可用则保留「仅收件」状态。IMAP 验证仍是接入前提，其他服务商不变。
- 验证：模拟 SMTP 回退、令牌请求、Graph 投递及密送隔离、接入保存/恢复和发件拦截；执行 `task verify`。不使用真实邮件或令牌，不启动或发版。

## 交付与验证

- SQLite v7 保存 SMTP、Graph 或仅收件发件模式；收件依然依赖真实 IMAP 探测。仅收件仍保存账号并启动同步，写信、定时、快捷回复及后台投递不会使用该账号发件。
- Outlook 授权增加委托 `Mail.Send`，Exchange 与 Graph 访问令牌分开；刷新操作串行更新加密凭据。Graph 保留既有队列和 MIME 特性，专用出站密送头不写入归档；受理状态不确定时不会自动重投。
- `task verify` 通过：格式检查、Lint、类型检查、154 项 Node 测试、16 项 Vitest 测试、Go vet、Go 全包测试与开发构建。未运行安装或启动应用、未发布、未使用真实账号发送邮件。
- 本地复测：覆盖安装后，重新授权 IMAP 已通过的 Outlook 账号并授予代发权限，确认设置显示「Graph 发件」后验证实际投递；本改动不绕过其他账号的 IMAP 拒绝。
- 关联：[架构概览](../../../../../architecture/OVERVIEW.md)、[产品范围](../../../../../product/PRD.md)、[Alpha 13 打包记录](TASK-20261129-006-windows-alpha-signing.md)。
