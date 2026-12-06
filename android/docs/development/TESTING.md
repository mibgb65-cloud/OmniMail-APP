# Android 端测试规范

- 核心协议解析、状态流转、安全校验、隐私脱敏与存储迁移须配套确定性自动化单测；**严禁依赖真实外部邮箱凭据或公网连接**。
- HTTP 网关适配器统一使用 `okhttp3.mockwebserver.MockWebServer` 验证请求头、公网主机守卫、超时与异常码映射。

## 当前自动化单测矩阵

- **`:core:data:testDebugUnitTest`**（52 项单元测试）：
  - `PrivacyAndBusinessTest`：验证 5 步 `PrivacyGuard` 私钥/钓鱼永久硬拦截、验证码 `[REDACTED_CODE]` 打码、动态码提取、中英文邮件历史引用剥离、重复联系人 `+alias` 识别合并与 RFC3834 防循环判定。
  - `SecurityAndProbeTest`：验证输入边界校验、应用专用密码去空格规范化、公网主机 SSRF 拦截与 4 阶段连接握手探测报告。
  - `AccountProxyAndImageGuardTest`：通过本地 Loopback Mock `ServerSocket` 与 `MockWebServer` 验证 HTTP CONNECT Basic Auth 隧道（含 `407` 拒绝阻断）、SOCKS5 RFC 1928/1929 认证与 `ATYP=0x03` 远端域名解析、专用代理不可达时握手/OAuth/Outbox 严格阻断直连（Fail-Closed）而本地缓存保持离线可读、三态路由优先级以及外链图片经账户代理安全转发与 SVG 拦截。
  - `ImapIdleAndStabilityTest`：验证 RFC 2177 `IMAP IDLE` 的 `EXISTS` 实时到达、`SocketTimeoutException` 24 分钟心跳自动续期、服务端拒绝降级、`AUTH_EXPIRED` 防空转保护、网络瞬断指数退避以及应用退后台即时发送 `DONE` 关闭连接交接 `WorkManager`。
  - `HttpAdaptersTest`：通过 `MockWebServer` 验证 JMAP Session / Submission、OpenAI 兼容 BYOK 网关与免密翻译客户端。
  - `ImapMessageTest` & `HtmlSandboxAndAttachmentTest`：验证 IMAP 报文头、相邻 RFC 2047 编码块合并与 `GB2312/GBK` 中文正文解码、网易登录前后 RFC2971 `ID` 与多行 `* SEARCH` / `UID SEARCH ALL` 老邮件回退、SMTP `AUTH PLAIN → LOGIN` 协商回退、`.ics` 日历邀请解析、SPF/DKIM/DMARC 仿冒预警、`HtmlMailSandboxSanitizer` 脚本剥离与追踪器拦截/放行、内联 `cid:` Data URI 映射、附件按需加密缓存及零敏感信息诊断报告审计。
  - `HistoryBackfillAndPaginationTest`：验证 `30天/90天/180天/1年/全部历史` 同步窗口、IMAP 分段回填与 `UIDVALIDITY` 变更复位、暂停/继续与故障断点续传、全程零通知静默入库、People Chat 复合游标分页以及按联系人定向补齐不破坏文件夹主回填游标。
  - `LiveBackendReadinessTest`：验证纯 HTML 邮件正文脱敏转纯文本、加密附件仓落盘与 RFC 5322 `multipart/mixed` 封装、已发送归档、Gmail 465→587 自动回退、清空内置演示数据以及 OAuth2 PKCE 令牌交换与 Gmail REST / Microsoft Graph HTTPS 发信回退。
  - `RepositoryIntegrationTest`、`SandboxCompatibilityTest` & `CacheAndCitationTest`：验证多空间切换、HMAC 私有分词全文搜索与组合过滤、邮件归档/稍后处理/撤销、Outbox 撤回与异常修复重试、离线沙盒握手及跨词 AI 溯源问答。
- **`:app:testDebugUnitTest`**（8 项单元测试）：
  - `MockBundleAndViewModelTest`：验证 `MockOmniMailRepositoryBundle`、`OmniSessionViewModel` 导航栈与共享轴 `targetContentZIndex`、120Hz/LTPO 同分辨率刷新率档位协商、外部 OAuth2 PKCE `oauth2redirect` 回调接入、私密空间系统通知脱敏与验证码快捷动作裁决、空间锁屏切换与防呆守卫。
