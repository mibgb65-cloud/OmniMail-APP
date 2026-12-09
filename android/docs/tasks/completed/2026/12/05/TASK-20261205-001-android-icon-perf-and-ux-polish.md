# TASK-20261205-001：Android 端桌面品牌图标对齐、包体瘦身与列表/安全锁体验优化

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`ADR-001`](../../../../../decisions/ADR-001-android-tech-stack-and-architecture.md) · [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`BUILD.md`](../../../../../development/BUILD.md)

## 1. 原始需求与问题背景

初版 Android 客户端已完成画板 `00` ~ `14` 页面与 `:core:data` 数据层联调，针对初版评审实施本轮专项优化：
1. **品牌图标与桌面图标对齐桌面端**：补齐 Android 系统桌面自适应启动器图标（Adaptive Icon），并将应用内 `OmniLogoTile` 与桌面端官方四色折纸飞机品牌图标（`desktop/frontend/src/assets/brand/logo.svg` / `logo-dark.svg`）完全统一。
2. **安装包体积瘦身**：初版引入全量 `material-icons-extended` AAR（34 MB）导致 Debug DEX 膨胀至 62.6 MB，需按需提取轻量矢量图标并开启 Release R8 混淆与资源收缩。
3. **长列表虚拟化与细节体验加固**：收件箱、文件夹邮件流、搜索结果与对话气泡流升级为 `LazyColumn` 虚拟化渲染，补齐收件箱下拉刷新、软键盘 `imePadding()` 避让、手动亮暗主题切换时的系统状态栏反色联动及微触觉反馈（Haptics）。
4. **原生生物识别锁屏与防截屏保护**：接入系统硬件级 `BiometricPrompt` 认证与私密空间 `FLAG_SECURE` 近期任务防窥保护。

## 2. 完成内容

1. **100% 复刻桌面端四色折纸飞机品牌图标**：
   - 新增 `app/src/main/res/mipmap-anydpi-v26/ic_launcher.xml`、`ic_launcher_round.xml`、自适应前景/背景/单色 Vector Drawable（直接转译 `logo.svg` 128×128 四色线性渐变路径并按 0.66 安全区居中）及 `mdpi` ~ `xxxhdpi` 回退 PNG，在 `AndroidManifest.xml` 正式绑定。
   - 重写 `OmniLogoTile.kt`，按浅色（`logo.svg`）与深色（`logo-dark.svg`）双模精确绘制四色渐变折纸飞机与高光折痕。
2. **APK 体积大幅缩减**：
   - 将实际使用的 47 个矢量图标封装为 `:core:designsystem/icon/` 下的 4 个轻量文件（均 `<= 51` 行），移除 `material-icons-extended` 依赖并完善 `proguard-rules.pro`。
   - `app-debug.apk` 由 **62.60 MB** 降至 **32.14 MB**（缩减 **48.7%**）；开启 R8 与资源压缩的 `app-release-unsigned.apk` 仅 **4.19 MB**（较初版缩减 **93.3%**）。
3. **虚拟化列表、下拉刷新与系统栏/输入栏打磨**：
   - `UnifiedInboxScreen`、`PeopleChatListScreen`、`PeopleChatDetailScreen`、`FolderMessagesAndAttachments`、`GlobalSearchAndFilter` 全量升级 `LazyColumn` + `animateItem()`，统一收件箱接入 Material 3 `PullToRefreshBox` 与下拉触感反馈。
   - `OmniTheme.kt` 补充 `WindowCompat.getInsetsController` 同步切换状态栏/导航栏图标亮暗外观；写信、快速回复、对话详情与全局搜索补充 `imePadding()`。
4. **硬件级生物识别与隐私窗口保护**：
   - `MainActivity` 升级继承 `FragmentActivity`，新增 `BiometricAuthHelper` 调用原生 `BiometricPrompt`（兼容指纹/面容/设备锁屏凭据及无硬件录入模拟器的优雅回退），并在保险箱锁定或处于私密空间时自动启用 `WindowManager.LayoutParams.FLAG_SECURE`。

## 3. 验证结果

- **源码行数红线**：扫描 `android/` 下全部 124 个手写 `.kt`、`.kts`、`.xml` 文件，**0 个文件超过 200 行**（最大值 199 行）。
- **单元测试与双包构建**：`:core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:assembleDebug :app:assembleRelease` 全部零错误通过。
- **Android 15 模拟器（`OmniMail_Pixel_9_Pro_XL`）实机验收**：系统应用抽屉中的自适应圆形图标、浅色与深色模式下的收件箱顶栏品牌砖块、下拉刷新手势、状态栏图标反色及全套轻量矢量图标均渲染无误。
