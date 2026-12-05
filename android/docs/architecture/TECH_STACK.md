# Android 端技术栈

选型背景与取舍详见 [`ADR-001`](../decisions/ADR-001-android-tech-stack-and-architecture.md)。

| 领域 | 选型与版本 | 用途与约束 |
| --- | --- | --- |
| 构建与系统基线 | Gradle `8.14.5` · AGP `8.13.2` · JDK `17`（本机推荐 JDK `21` 运行 Gradle） | `minSdk = 28`（Android 9.0），`compileSdk = 35` / `targetSdk = 35`（Android 15 Edge-to-Edge 与预测返回） |
| 语言与异步流 | Kotlin `2.1.10` · Coroutines `1.10.1` · Serialization `1.8.0` | 统一不可变状态流（`StateFlow` / `Flow`）与无反射 JSON 序列化 |
| 声明式 UI 与自适应 | Jetpack Compose BOM `2025.02.00` · Material 3 · `material-icons-core` + 自研按需矢量图标集 · WindowSizeClass · Navigation Compose `2.8.8` | 承载 44 项 DTCG 双模语义令牌、三层材质、桌面端一致品牌矢量图标及 `<600dp` / `>=600dp` 单双栏响应式切换（禁用巨型 `material-icons-extended` 以控制包体） |
| 本地优先持久化 | Room `2.6.1`（KSP `2.1.10-1.0.31`）· SQLite FTS4 · DataStore Preferences `1.1.3` | 按工作空间物理分库、AES-256-GCM 行级密文存储与 HMAC-SHA256 私有词元全文检索 |
| 安全凭据与生物识别 | Android Keystore（StrongBox 优先 / AES-256-GCM）· `androidx.biometric:biometric:1.1.0` · `FLAG_SECURE` | 零明文保存授权码、Token 与 BYOK 密钥；承载私密空间原生 `BiometricPrompt` 指纹/面容/锁屏凭据解锁与近期任务防窥 |
| 网络与协议适配 | OkHttp `4.12.0` + 原生 TLS Socket（IMAP / SMTP） | 支持 JMAP / BYOK AI / 免密翻译 HTTPS 调用，严格公网主机校验且禁用不安全重定向 |
| 自动化测试 | JUnit `4.13.2` · `kotlinx-coroutines-test` · OkHttp `MockWebServer` | 纯本地确定性单元测试，严禁依赖真实邮箱凭据或公网连接 |

## 新增依赖原则

- 优先使用 Android Jetpack 官方组件、Kotlin 标准生态与系统原生安全能力，不引入包含遥测上报或闭源云端 SDK 的三方库。
- 变更核心依赖版本或引入新三方库须同步更新 [`gradle/libs.versions.toml`](../../gradle/libs.versions.toml) 与本文档。
