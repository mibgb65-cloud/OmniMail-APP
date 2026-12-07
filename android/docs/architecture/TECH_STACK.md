# Android 端技术栈

选型背景与取舍详见 [`ADR-001`](../decisions/ADR-001-android-tech-stack-and-architecture.md)。

| 领域 | 选型与版本 | 用途与约束 |
| --- | --- | --- |
| 构建与系统基线 | Gradle `8.14.5` · AGP `8.13.2` · JDK `17`（本机推荐 JDK `21` 运行 Gradle） | `minSdk = 28`（Android 9.0），`compileSdk = 35` / `targetSdk = 35`（Android 15 Edge-to-Edge、预测返回与 120Hz LTPO 自适应帧率） |
| 语言与异步流 | Kotlin `2.1.10` · Coroutines `1.10.1` · Serialization `1.8.0` | 统一不可变状态流（`StateFlow` / `Flow`）与无反射 JSON 序列化 |
| 声明式 UI 与自适应 | Jetpack Compose BOM `2025.02.00` · Material 3 · `material-icons-core` + 自研按需矢量图标集 · WindowSizeClass · Navigation Compose `2.8.8` | 承载 44 项 DTCG 双模语义令牌、三层材质、`OmniMotion` 共享轴动效、桌面端一致品牌矢量图标及 `<600dp` / `>=600dp` 单双栏响应式切换 |
| 本地优先持久化与后台调度 | Room `2.6.1`（KSP `2.1.10-1.0.31`）· SQLite FTS4 · DataStore Preferences `1.1.3` · WorkManager `2.10.0` | 按工作空间物理分库、AES-256-GCM 行级密文与加密附件存储、HMAC-SHA256 私有词元全文检索与联网低功耗后台周期增量同步 |
| 安全凭据、生物识别与授权宿主 | Android Keystore（TEE 信封加密 KEK + 内存 DEK）· `androidx.biometric:biometric:1.1.0` · `androidx.browser:browser:1.8.0` · `FLAG_SECURE` | 零明文保存授权码、OAuth2 PKCE 刷新令牌与 BYOK 密钥；Chrome Custom Tabs 承载系统级隔离授权；私密空间原生 `BiometricPrompt` 解锁与近期任务防窥 |
| 网络与协议适配 | OkHttp `4.12.0` + 原生 TLS Socket（IMAP / SMTP） | 支持 IMAP/SMTP（含 Gmail 465→587 回退与多附件 MIME）、JMAP、OAuth2 PKCE + Microsoft Graph / Gmail HTTPS 发信回退及 BYOK AI 调用 |
| 自动化测试 | JUnit `4.13.2` · `kotlinx-coroutines-test` · OkHttp `MockWebServer` | 纯本地确定性单元测试，严禁依赖真实邮箱凭据或公网连接 |

## 新增依赖原则

- 优先使用 Android Jetpack 官方组件、Kotlin 标准生态与系统原生安全能力，不引入包含遥测上报或闭源云端 SDK 的三方库。
- 变更核心依赖版本或引入新三方库须同步更新 [`gradle/libs.versions.toml`](../../gradle/libs.versions.toml) 与本文档。
