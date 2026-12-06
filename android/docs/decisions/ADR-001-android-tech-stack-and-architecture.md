# ADR-001：Android 端技术选型、模块分层与协议复用边界

- **状态**：已采纳（2026-12-04）
- **决策范围**：`android/` 客户端工程

## 背景

OmniMail 桌面端已基于 Wails v3 + Go + React 19 实现本地优先（Local-First）、无云端登录的多邮箱统一工作台。现启动 Android 客户端开发，需对照高保真设计稿 `OmniMail-Mobile.fig`（15 个设计画板、44 个 W3C DTCG 浅/深双模令牌、3 层空间材质、390dp 单栏与 `>=600dp` 折叠屏双栏自适应），在严格不影响 `desktop/` 与 `ios/` 的前提下确立 Android 原生技术栈、模块边界与后端能力复用策略。

## 选型与架构决策

### 1. 客户端核心技术栈：Kotlin 2.0 + Jetpack Compose

- **语言与并发**：采用 **Kotlin 2.0.21** + **Kotlin Coroutines / Flow**，编译目标 JDK 17（兼容本机 JDK 21 构建环境），`minSdk = 28`（Android 9.0，满足现代 Keystore 生物识别与 WebView 安全隔离能力），`compileSdk = 35` / `targetSdk = 35`（全面适配 Android 15 Edge-to-Edge 与预测性返回手势）。
- **声明式 UI 与自适应布局**：采用 **Jetpack Compose（Material 3 基础能力 + 自定义 OmniDesignSystem 语义令牌层）**、Navigation Compose 与 WindowSizeClass（`<600dp` 单栏悬浮胶囊底栏，`>=600dp` 折叠屏/小平板双栏主从视图）。
  - *取舍说明*：相比 WebView 混合套壳或跨端框架，原生 Kotlin + Compose 能原生承载三层空间材质、60/120fps 列表滑动手势、预测返回动画、系统状态栏/手势导航栏精细避让、Android Keystore / BiometricPrompt 安全锁以及桌面 Widget / Share Sheet 等系统级集成，同时与后续独立演进的 iOS SwiftUI 端保持纯粹的领域模型与设计令牌同源对齐。

### 2. 本地优先存储与安全凭据边界

- **多空间物理隔离**：延续桌面端 `profiles/<spaceId>/` 理念，每个本地空间维护独立的 SQLite 数据库（Room + SQLite FTS 全文检索索引）与附件缓存目录，切换空间或启用安全锁时严格清理内存敏感态。
- **零明文凭据盒**：使用 Android Keystore（AES-256-GCM 硬件背书密钥）封装 `CredentialVault` 存储 OAuth 刷新令牌、IMAP/SMTP 授权码、JMAP Token 与 BYOK AI 密钥；禁止将任何密码、令牌或邮件正文写入 Logcat、SharedPreferences 明文或崩溃日志。
- **高危操作与安全锁**：集成 `androidx.biometric:biometric` 承载空间解锁与清空/删除账户等高危动作二次校验。

### 3. 桌面端业务能力复用边界

- **复用设计语义与业务协议，不强耦合桌面进程**：OmniMail 坚持零中心化业务后端架构，桌面端 Go 服务面向本机 Wails 宿主运行，Android 端作为独立移动终端直连邮箱服务商（IMAP/SMTP、JMAP、OAuth2 PKCE、Microsoft Graph / Gmail HTTPS 发信回退）与用户自配 BYOK AI 网关。
- **直接对齐复用的桌面端规范**（参考 [`desktop/docs/architecture/OVERVIEW.md`](../../../desktop/docs/architecture/OVERVIEW.md)）：
  1. **10 家邮箱服务商预设与 4 步握手探测模型**（DNS → TLS → IMAP/JMAP → SMTP/Submission，区分配置缺失、授权取消与协议握手受阻）。
  2. **统一数据模型与状态机**：多空间（WorkspaceProfile）、邮箱账户与代理策略（MailAccount / ProxyPolicy）、邮件与会话聚合（MailThread / MailMessage）、联系人对话归并与引用剥离（PeopleChatThread / ChatBubble）、持久化待发送队列与防呆撤回（OutboxJob）、日历邀请 `.ics` RSVP、本地自动化规则与休假回复、以及 5 步 `PrivacyGuard` 分级敏感邮件守卫（硬拦截与验证码 `[REDACTED_CODE]` 打码）。

### 4. 多模块物理边界（支撑前后端并行演进）

为满足单文件 `<= 200` 行编码红线与前后端并行开发零冲突要求，`android/` 拆分为 4 个 Gradle 模块：

- `:core:contract`：纯 Kotlin 领域实体、状态枚举、Repository 接口契约与确定性演示/测试样本集（前后端唯一共享契约边界）。
- `:core:designsystem`：44 个 DTCG 浅/深双模语义令牌、排印阶梯、三层材质容器（Canvas / ElevatedSheet / FrostedDock）、品牌图标与公共原子/复合组件。
- `:core:data`：Room 数据库、FTS 检索、Keystore 凭据盒、邮箱服务商预设、网络协议/AI 隐私守卫适配器及全部 Repository 真实实现与单元测试。
- `:app`：Activity 宿主（Edge-to-Edge + 预测返回）、响应式导航图、各业务域 Feature 页面、ViewModel 及用于独立 UI 验收的可切换 Mock Repository 绑定层。

## 后果与约束

- 所有手写 `.kt` 源码文件严格控制在 200 行以内，按功能域分子包组织。
- 前端可在 `:core:designsystem` 与 `:app` 中基于 `:core:contract` 独立还原全部高保真页面与交互状态；后端在 `:core:data` 中独立完成持久化、协议适配与单测，联调阶段通过依赖注入容器无缝切换为 `:core:data` 真实数据源。
