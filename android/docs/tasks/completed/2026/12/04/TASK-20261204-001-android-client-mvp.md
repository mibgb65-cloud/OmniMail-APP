# TASK-20261204-001：OmniMail Android 客户端首期架构、高保真 UI 还原与业务数据层开发

- **状态**：Completed
- **日期**：2026-12-04
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`ADR-001`](../../../../../decisions/ADR-001-android-tech-stack-and-architecture.md) · [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`PRD.md`](../../../../../product/PRD.md)

## 1. 原始需求与目标

在独立 Git Worktree 中构建 OmniMail Android 客户端工程（严格不触碰原工作区、`desktop/` 与 `ios/`）：
1. 基于 `OmniMail-Mobile.fig`（画板 `00` ~ `14`）还原 44 项 W3C DTCG 浅/深双模令牌、三层空间材质、Edge-to-Edge 安全区适配、`>=600dp` 折叠屏双栏布局及全量移动端交互流程。
2. 对齐桌面端本地优先与零云端理念，实现按工作空间隔离的加密 Room SQLite 存储、HMAC 私有词元 FTS4 检索、Android Keystore 凭据盒、10 家邮箱服务商预设与 4 步握手探测、邮件收发状态机、People Chat 对话聚合、日历邀请、自动化规则及 5 步 `PrivacyGuard` 隐私守卫。
3. 由主调度 Agent 实际派生两个独立子 Agent（前端：Antigravity / Gemini 4 Carbon High；后端：OpenAI Codex / GPT-6.2 Sol xhigh）并行交付，完成设计还原与代码安全审核、真实数据层联调、单元测试及模拟器 APK 安装截图验收。

## 2. 实际交付内容

- **公共构建与共享契约（`:core:contract`）**：定义账户与空间、邮件与安全、写信与对话、日历/规则/AI 领域实体及 `OmniMailRepositoryBundle` 7 大接口与种子数据。
- **前端设计与全页面还原（`:core:designsystem` + `:app`）**：落地 44 项双模令牌（含深色模式低亮度头像自动提亮）、公共组件库、可插拔 `MockOmniMailRepositoryBundle` 以及画板 `01` ~ `14` 全部页面、抽屉与状态横幅，并通过 `OmniAppContainer.fromContext` 完成对 `:core:data` 的正式联调绑定。
- **后端存储、协议与安全业务层（`:core:data`）**：落地多空间独立加密 Room 数据库、FTS4 私有分词索引、`AndroidKeystoreCredentialVault`、输入边界与公网主机校验、IMAP/SMTP/JMAP 与 BYOK 网关客户端、5 步 `PrivacyGuard`、引用剥离及 `OutboxDispatcher`。

## 3. 验证结果与未覆盖边界

- **代码规范门禁**：`android/` 下全部 `108` 个手写 `.kt` / `.xml` 源码文件均严格 `<= 200` 行（最长 197 行，`0` 个违规），UTF-8 无 BOM。
- **构建与自动化单测**：使用 `JDK 21` 执行 `.\gradlew.bat :core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:assembleDebug --no-daemon` 全部通过（`:core:data` 33 项单测 + `:app` 宿主单测全绿），产出 `app/build/outputs/apk/debug/app-debug.apk`。
- **模拟器真机截图验收**：启动 `OmniMail_Pixel_9_Pro_XL` 模拟器安装 APK，实机截图核验统一收件箱（浅/深双模）、会话阅读器与双语对照翻译、文件夹与生产力中枢、People Chat 对话列表与沉浸气泡流、Omni AI 隐私审计与 FTS 溯源问答、撰写新邮件、设置与安全中心以及横屏 `>=600dp` 双栏主从视图。
- **尚未验证事项**：未使用真实公网邮箱账号发起在线 OAuth2 PKCE 浏览器回调及真实外网 SMTP 邮件投递；系统级 `WorkManager` 后台长驻调度留待下一迭代接入。
- **提交记录**：已在独立分支 `feature/android-client` 完成结构化提交（`97e2e02`、`a8f9be8` 及前端与文档验收提交），未向远程推送或合并至受保护分支。
