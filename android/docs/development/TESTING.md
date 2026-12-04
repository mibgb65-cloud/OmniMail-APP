# Android 端测试规范

- 核心协议解析、状态流转、安全校验、隐私脱敏与存储迁移须配套确定性自动化单测；**严禁依赖真实外部邮箱凭据或公网连接**。
- HTTP 网关适配器统一使用 `okhttp3.mockwebserver.MockWebServer` 验证请求头、公网主机守卫、超时与异常码映射。

## 当前自动化单测矩阵

- **`:core:data:testDebugUnitTest`**（33 项单元测试）：
  - `PrivacyAndBusinessTest`：验证 5 步 `PrivacyGuard` 私钥/钓鱼永久硬拦截、验证码 `[REDACTED_CODE]` 打码、动态码提取、中英文邮件历史引用剥离、重复联系人 `+alias` 识别合并与 RFC3834 防循环判定。
  - `SecurityAndProbeTest`：验证输入边界校验、Gmail 16 位应用专用密码去空格规范化、公网主机 SSRF 拦截与 4 阶段连接握手探测报告。
  - `HttpAdaptersTest`：通过 `MockWebServer` 验证 JMAP Session / Submission、OpenAI 兼容 BYOK 网关与免密翻译客户端。
  - `ImapMessageTest`：验证 IMAP 报文头、MIME 解码与 `.ics` 日历邀请解析。
  - `RepositoryIntegrationTest` & `SandboxCompatibilityTest`：验证多空间切换、HMAC 私有分词全文搜索与组合过滤、邮件归档/稍后处理/撤销、Outbox 撤回与异常修复重试、离线沙盒握手及跨词 AI 溯源问答。
- **`:app:testDebugUnitTest`**：
  - `MockBundleAndViewModelTest`：验证 `MockOmniMailRepositoryBundle`、`OmniSessionViewModel` 导航栈、空间锁屏切换、防呆守卫与外部 `mailto:` / `ACTION_SEND` Intent 解析。
