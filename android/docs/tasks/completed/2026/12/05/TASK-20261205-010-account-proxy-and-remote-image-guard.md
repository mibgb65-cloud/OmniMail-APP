# TASK-20261205-010：账户级三态独立网络代理与外链图片受控防泄漏转发

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`PRD.md`](../../../../../product/PRD.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`TESTING.md`](../../../../../development/TESTING.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 实施内容与工程决策（对标桌面端 #64）

1. **三态网络路由与 Keystore 凭据隔离**：
   - 新增 [`ProxyModels.kt`](../../../../../../core/contract/src/main/kotlin/app/omnimail/core/contract/model/ProxyModels.kt)（`AccountProxyRouteMode`：`FOLLOW_WORKSPACE` / `DEDICATED` / `FORCE_DIRECT`）与 [`AccountProxyConfigComponents.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/onboarding/AccountProxyConfigComponents.kt)，在邮箱接入向导与「设置 → 邮箱账户与隔离空间」同步提供账户级独立代理配置抽屉及空间默认代理卡片；
   - 代理密码统一经 Android Keystore 信封加密写入 `CredentialVault` 独立槽位，回显时脱敏置空，移除账号或清空演示数据时级联擦除。
2. **原生 HTTP CONNECT / SOCKS5 隧道与 Fail-Closed 阻断直连**：
   - 新建 [`ProxySocketDialer.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/network/ProxySocketDialer.kt) 与 [`ProxyRouteResolver.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/network/ProxyRouteResolver.kt)，原生实现 HTTP(S) CONNECT（含 Basic Auth）与 SOCKS5（RFC 1928 + RFC 1929 用户名密码认证 + `ATYP=0x03` 远端域名解析零本机 DNS 泄漏）；
   - 贯通 4 阶段握手探测、OAuth2 PKCE 唤起浏览器前预检、IMAP 收信/回填/附件下载、SMTP 发信以及 JMAP / Gmail REST / Microsoft Graph HTTPS 请求；
   - 严格执行 Fail-Closed 策略：专用代理不可达或认证失败时立即抛 `ProxyUnreachableException` 阻断外部请求，绝不回退本机直连；本地加密缓存邮件与搜索保持离线可读，Outbox 待发任务进入可重试状态。
3. **阅读器外链图片防本机 IP 泄漏**：
   - 升级 [`MailHtmlSandboxWebView.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/detail/MailHtmlSandboxWebView.kt) 的 `shouldInterceptRequest`，单封放行远程图片时全面接管 HTTPS 图片请求并交由 `MailRepository.fetchSanitizedRemoteImage` 按所属账户的代理路由受控拉取（剥离 Cookie/Referer、校验公网 HTTPS 与 `<= 4 MB` 体积并硬拦截 `image/svg+xml`），防止系统 `WebView` 绕过应用代理直连暴露本机 IP。

## 2. 验证记录

- 新增 [`AccountProxyAndImageGuardTest.kt`](../../../../../../core/data/src/test/kotlin/app/omnimail/core/data/AccountProxyAndImageGuardTest.kt)（Loopback Mock `ServerSocket` 离线隧道单测），全仓单元测试增至 `58` 项（`:core:data` 50 项 + `:app` 8 项）全部通过；
- 全仓手写文件行数检查：`0` 个超过 200 行，`0` 个 UTF-8 BOM；
- 门禁构建：`task android:verify`（含单测、`:app:lintDebug`、`:app:assembleDebug`）全部 `BUILD SUCCESSFUL`。
