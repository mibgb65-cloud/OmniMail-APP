# Android 端当前状态

- **工程与架构基线**：已完成 [`ADR-001`](../decisions/ADR-001-android-tech-stack-and-architecture.md) 确立 Kotlin 2.1 + Jetpack Compose + Room（行级加密 + HMAC 私有分词 FTS4）+ Android Keystore 四模块架构（`:core:contract`、`:core:designsystem`、`:core:data`、`:app`）。
- **高保真 UI 与业务联调**：已完成 `OmniMail-Mobile.fig` 画板 `00` ~ `14` 对应的 44 项 DTCG 双模语义令牌、公共组件库、单栏/折叠屏双栏自适应页面以及 `:app` 与 `:core:data` 全部 7 个真实 Repository 的联调落库与模拟器截图验收（详见 [`TASK-20261204-001`](../tasks/completed/2026/12/04/TASK-20261204-001-android-client-mvp.md)）。
- **品牌图标对齐、包体瘦身与真机稳定性加固**：已完成桌面自适应启动图标与应用内 `OmniLogoTile` 100% 同步桌面端四色渐变折纸飞机品牌图标；移除巨型扩展图标库并输出可直接安装的已签名 `4.22 MB` R8 瘦身包（Debug 包 `30.35 MB`）；全量升级 `LazyColumn` 虚拟化列表、下拉刷新、原生 `BiometricPrompt` 生物识别及隐私空间 `FLAG_SECURE` 防截屏保护；采用硬件 TEE KEK + 内存缓存 DEK 信封加密与全链路 `Dispatchers.IO` 隔离彻底解决真机 StrongBox 并发槽溢出与主线程阻塞导致的 10 秒闪退（详见 [`TASK-20261205-001`](../tasks/completed/2026/12/05/TASK-20261205-001-android-icon-perf-and-ux-polish.md)、[`TASK-20261205-002`](../tasks/completed/2026/12/05/TASK-20261205-002-fix-10s-crash-keystore-and-anr.md)）。
- **下一阶段重点**：接入系统 Custom Tabs / 浏览器 OAuth2 PKCE 实时回调、Microsoft Graph / Gmail HTTPS 发信回退、`WorkManager` 后台增量同步调度及真实文件选择器 URI 附件流。
