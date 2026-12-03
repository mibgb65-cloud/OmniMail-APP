# TASK-20261129-004：区分 Outlook IMAP 失败命令及实际连接路径

- 状态：Completed（用户已确认实际失败阶段；原账号的 IMAP 拒绝未解决）
- 实现提交：`6b12014`；纳入 [Windows Alpha v0.0.2-alpha.13](TASK-20261129-005-outlook-graph-sending.md)。
- 现象：用户确认从显式邮箱兼容路径重新授权，同一账号仍返回 `NO User is authenticated but not connected.`。两版待对照 exe 均内置同一 Client ID；检查的活跃空间未设置覆盖，当前 Windows 系统及环境变量无显式代理。独立匿名探测已确认官方服务器的 TLS、问候和 `CAPABILITY` 正常。
- 范围：不再调整 OAuth 权限和账号身份选择。将实际失败的 IMAP 命令与实际拨号路径放到已有脱敏诊断详情中；不采集 IMAP 报文、不记录令牌、代理地址和真实邮箱。
- 验证：用本地 IMAP 服务器模拟问候失败及 XOAUTH2 拒绝，测试直连、代理隧道和回退路由；运行 `task verify`。

## 交付与验证

- IMAP 失败详情附加实际阶段和可用的连接路径，保留原始错误类型与既有脱敏机制；未改变 OAuth、路由优先级、同步或探测步骤。
- 公共服务器的匿名只读探测通过：TLS 1.3、`GREETING OK`、`CAPABILITY OK` 且提供 `AUTH=XOAUTH2`，没有发送邮箱地址或令牌。
- 本地问候、认证拒绝和三类连接路径模拟测试各连续通过 10 次；最终 `task verify` 通过并生成开发版。用户后续截图确认原失败账号的拒绝发生在 `AUTHENTICATE XOAUTH2 / 直连`，未证明该账号已恢复。另一测试账号 IMAP 正常但 SMTP 被禁用，由 [任务 005](TASK-20261129-005-outlook-graph-sending.md) 处理。
- 相关：[架构概览](../../../../../architecture/OVERVIEW.md)。
