# TASK-20261205-007：Android 端真实多服务商 IMAP/SMTP 收发联调与协议边界加固

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`PRD.md`](../../../../../product/PRD.md) · [`TESTING.md`](../../../../../development/TESTING.md) · [`CODING_RULES.md`](../../../../../development/CODING_RULES.md)

## 1. 背景与预检定位的协议隐患

为在 Android 15 模拟器上完成真实公网 IMAP/SMTP 邮箱端到端收发闭环验收（清空内置演示数据 → 4 阶段实时握手 → 真实 IMAP 拉信 → 真实跨邮箱 SMTP 发信与下拉刷新收信确认），对照桌面端 `desktop/internal/mailproto` 成熟基线审查 Android 协议与队列实现，定位并修复了以下关键问题：

1. **网易邮箱（163/126/yeah）RFC2971 `ID` 握手顺序与入站探测补全**：
   - `SocketProbeTransport.authenticateImap` 升级为在 `LOGIN`（含 `AUTHENTICATE PLAIN` 回退）认证通过后补发标准 `ID` 指令以解锁网易 Coremail 会话，并在 `SocketProbeTransport.inbound` 阶段追加 `EXAMINE INBOX` 实测校验。
2. **跨国公网 IMAP 长会话预算、多行 `SEARCH` 与老邮件回退**：
   - `ImapInboxClient.fetch` 会话超时扩展至 `60s`（单次读超时 `15s`），并新增 `MailWire.readLiteralCapped` 流式截断读取超大字面量，防止超出缓存预算的大邮件中断整条连接；
   - `readSearch` 支持累加服务端分多行返回的 `* SEARCH` UID 列表，并在时间窗 `UID SEARCH SINCE` 为空时自动回退 `UID SEARCH ALL` 拉取最近 20 封存量邮件。
3. **MIME 头相邻编码块合并与中日韩字符集兼容**：
   - `ImapCachedMessage.decodeWords` 按 RFC 2047 折叠相邻编码词（`?= =?`）间的空白；`findCharset` 补齐 `gb2312 → GBK` 与 `ks_c_5601-1987 → EUC-KR` 超集映射。
4. **SMTP 认证/端口容灾回退与 11 大直连预设向导联动**：
   - `SmtpSession.authenticate` 支持在服务端通告 `PLAIN LOGIN` 且 `AUTH PLAIN` 被拒时自动切换 `AUTH LOGIN`；`openSmtpWithFallback` 对全部标准 465 端口服务商开放建连超时自动回退 `587 STARTTLS`；
   - `OmniDemoSeed` 与 `ProviderCatalog` 补齐 `Linux.do` 预设并筛除独立智能体连接器；`OnboardingWizardScreen` 支持输入邮箱地址后自动识别域名联动切换服务商与收发主机，且接入成功后改为后台非阻塞增量拉信。
5. **Outbox 真实重发安全修复与空间/文件夹计数精修**：
   - 移除 `OutboxQueueScreen` 重发按钮遗留的演示凭据覆盖调用，补齐可读时间戳、投递中状态提示与 `SENT` 完成说明；
   - 修复 `WorkspaceRepository.observeWorkspaces` 动态账号数副标题与 `MailDataRepository.observeFolderCounters` / `FoldersHubScreen` 对已完成 Outbox 记录的待发徽标误计问题。

## 2. 验证结果

- **代码红线与单测门禁**：
  - 全仓手写源码/资源文件行数检查：`0` 个超过 200 行，`0` 个含 UTF-8 BOM；
  - 单元测试：`52` 项全部通过（`:core:data:testDebugUnitTest` 44 项 + `:app:testDebugUnitTest` 8 项）；
  - 静态检查与构建：`:app:lintDebug` `0` 错误，`v0.1.0-alpha.8` `assembleDebug`（`31.83 MB`）与已签名 R8 `assembleRelease`（`4.65 MB`）一次通过。
- **Android 15 模拟器（`emulator-5554`）真实公网 IMAP/SMTP 闭环实测**：
  - 说明：Release 包内置硬件安全策略（`!hardwareBacked && !debuggable` 拒绝软件 Keystore 落盘凭据），在无硬件 TEE 的模拟器上实测按预期拦截提示「此发布版本要求硬件凭据保护」；切换安装 Debug 开发包后完成全链路公网实测：
  1. 一键清空 4 个内置演示账号与样板邮件，通过接入向导直连接入 **网易 163**（4 阶段握手：`34ms / 307ms / 262ms / 210ms`）与 **Gmail**（跨国 4 阶段握手：`155ms / 2473ms / 2889ms / 3302ms`）；
  2. 统一收件箱成功聚合拉取双账户共 51 封真实远端邮件，触发状态栏系统通知，打开真实富文本商业周报邮件验证 `SPF/DKIM 已通过 · 已静默拦截 40 个远程追踪像素` 与零脚本 HTML 沙盒首屏渲染；
  3. 执行 **网易 163 → Gmail** 与 **Gmail → 网易 163** 双向真实 SMTP 发信（经 Outbox 10 秒倒计时 → `SENT` 归档至「已发送」），在统一收件箱下拉刷新即刻增量同步拉回新投递邮件并校验 `SPF / DKIM / DMARC 域名签名校验通过`。
