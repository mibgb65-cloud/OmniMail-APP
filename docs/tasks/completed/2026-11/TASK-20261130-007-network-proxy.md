# Issue #28：网络代理与 Gmail 发信降级

- 状态：Completed（代码与自动化验证）
- 需求：[GitHub Issue #28](https://github.com/mibgb65-cloud/OmniMail-APP/issues/28)
- 基线：独立工作区 `codex/issue-28-network-proxy`；从 JMAP v10 基线 `707eed9` 快进至含 Issue #25 的 `origin/dev`（`cd6173c`）。
- 提交：未提交；未推送、未打包或启动应用。

## 实现

- 空间级三模式代理与连通性测试；自定义模式只允许回环直连，代理失败不回退。应用保留系统模式已有的 TCP 回退行为。保存或切空间后应用策略；长连接同步工作器在代理变更后重新建立连接。
- 后台接入失败及握手详情可直达「同步与网络」并聚焦代理卡片；Gmail 应用专用密码的 SMTP 失败可转 OAuth。
- Gmail 465 连接断开时验证并使用 587 STARTTLS。OAuth 账户若 IMAP 可用且 SMTP 端口均不可用，通过 Gmail API profile 验证 HTTPS 443；SQLite v11 支持持久化 Gmail 发信通道，保留 JMAP v10 字段与关联数据。现有 Gmail 账户在发信建连阶段也支持切换，不因明确认证或证书错误降级。
- Gmail API 复用 MIME、密送与发件箱，401 只强制刷新一次。SMTP DATA 或 Gmail API 上传后失去响应时标记投递结果不确认，不自动换通道或重发。

## 验证和限制

- `task verify` 通过：格式、ESLint、TypeScript、前端构建、161 个 Node 测试、31 个 Vitest 测试、`go vet`、Go 测试和 Windows 开发版构建。`npm run build` 通过。
- 本地夹具覆盖严格代理、回环、SOCKS5 握手、空间切换、真实 STARTTLS 对话、SQLite v11 外键、401 强制刷新、发送响应丢失及前端操作。未访问真实 Gmail 账号，也未逐像素核对本地 Figma 画板。
- 自定义代理地址不保存明文凭据；Gmail HTTPS 通道要求 OAuth 项目启用 Gmail API。外部浏览器授权页仍按浏览器自身代理设置联网。
- 相关文档：[产品范围](../../../product/PRD.md) · [架构](../../../architecture/OVERVIEW.md)。
