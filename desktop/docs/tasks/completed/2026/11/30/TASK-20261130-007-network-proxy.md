# Issue #28：网络代理与 Gmail 发信降级

- 状态：Completed（代码已提交、自动化验证通过、Windows 本地 Alpha 已构建）
- 需求：[GitHub Issue #28](https://github.com/mibgb65-cloud/OmniMail-APP/issues/28)
- 基线：独立工作区 `codex/issue-28-network-proxy`；从 JMAP v10 基线 `707eed9` 快进至含 Issue #25 的 `origin/dev`（`cd6173c`）。
- 实现提交：`7aab96a`（`feat(mail): 支持网络代理与 Gmail 发信降级`）；代码按 `dev` 的 PR 流程合入，Alpha 19 安装包仅用于本地更新，不随 PR 上传或线上发版。

## 实现

- 空间级三模式代理与连通性测试；自定义模式只允许回环直连，代理失败不回退。应用保留系统模式已有的 TCP 回退行为。保存或切空间后应用策略；长连接同步工作器在代理变更后重新建立连接。
- 后台接入失败及握手详情可直达「同步与网络」并聚焦代理卡片；Gmail 应用专用密码的 SMTP 失败可转 OAuth。
- Gmail 465 连接断开时验证并使用 587 STARTTLS。OAuth 账户若 IMAP 可用且 SMTP 端口均不可用，通过 Gmail API profile 验证 HTTPS 443；SQLite v11 支持持久化 Gmail 发信通道，保留 JMAP v10 字段与关联数据。现有 Gmail 账户在发信建连阶段也支持切换，不因明确认证或证书错误降级。
- Gmail API 复用 MIME、密送与发件箱，401 只强制刷新一次。SMTP DATA 或 Gmail API 上传后失去响应时标记投递结果不确认，不自动换通道或重发。

## 验证和限制

- `task verify` 通过：格式、ESLint、TypeScript、前端构建、161 个 Node 测试、31 个 Vitest 测试、`go vet`、Go 测试和 Windows 开发版构建。`npm run build` 通过。
- 本地夹具覆盖严格代理、回环、SOCKS5 握手、空间切换、真实 STARTTLS 对话、SQLite v11 外键、401 强制刷新、发送响应丢失及前端操作。未访问真实 Gmail 账号，也未逐像素核对本地 Figma 画板。
- 自定义代理地址不保存明文凭据；Gmail HTTPS 通道要求 OAuth 项目启用 Gmail API。外部浏览器授权页仍按浏览器自身代理设置联网。
- 相关文档：[产品范围](../../../../../product/PRD.md) · [架构](../../../../../architecture/OVERVIEW.md)。

## Windows 本地更新包（2026-12-01）

- 从实现提交 `7aab96a` 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.19`；前端生产构建、Windows amd64 编译和 NSIS `/WX` 打包均成功。
- 主工作区产物：`dist/release/v0.0.2-alpha.19/OmniMail-windows-Setup-v0.0.2.alpha.19.exe`（8,063,696 字节）；复核产品版本 `v0.0.2-alpha.19`、PE 数字版本 `0.0.2.19`。
- SHA-256：`afe4c9ae312e0fcff410ef7ba0d4df8eda4496b04a376611cd3035c6ed00ed52`；目标安装包与同目录 `SHA256SUMS.txt` 一致。
- 签名：沿用 Alpha 18 的 `CN=OmniMail`（证书指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`），带 DigiCert SHA-256 时间戳。本机仍提示签名链终止于不受信任的根；未更改系统信任设置。
- 未启动应用或安装程序。更新前建议退出托盘程序并备份工作空间数据；升级后首次打开空间会执行 SQLite v11 迁移。
