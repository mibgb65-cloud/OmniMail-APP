# TASK-20261129-004：区分 Outlook IMAP 失败命令及实际连接路径

- 状态：Completed（诊断交付，真实账号仍待确认失败阶段）
- 现象：用户确认从显式邮箱兼容路径重新授权，同一账号仍返回 `NO User is authenticated but not connected.`。两版待对照 exe 均内置同一 Client ID；检查的活跃空间未设置覆盖，当前 Windows 系统及环境变量无显式代理。独立匿名探测已确认官方服务器的 TLS、问候和 `CAPABILITY` 正常。
- 范围：不再调整 OAuth 权限和账号身份选择。将实际失败的 IMAP 命令与实际拨号路径放到已有脱敏诊断详情中；不采集 IMAP 报文、不记录令牌、代理地址和真实邮箱。
- 验证：用本地 IMAP 服务器模拟问候失败及 XOAUTH2 拒绝，测试直连、代理隧道和回退路由；运行 `task verify`。

## 交付与验证

- IMAP 失败详情附加实际阶段和可用的连接路径，保留原始错误类型与既有脱敏机制；未改变 OAuth、路由优先级、同步或探测步骤。
- 公共服务器的匿名只读探测通过：TLS 1.3、`GREETING OK`、`CAPABILITY OK` 且提供 `AUTH=XOAUTH2`，没有发送邮箱地址或令牌。
- 本地问候、认证拒绝和三类连接路径模拟测试各连续通过 10 次；最终 `task verify` 通过并生成开发版。未用真实账号复测、未启动应用、未发布、未提交。
- 相关：[架构概览](../../../architecture/OVERVIEW.md)。
