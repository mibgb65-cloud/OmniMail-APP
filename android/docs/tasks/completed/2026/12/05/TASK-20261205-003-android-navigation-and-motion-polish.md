# TASK-20261205-003：Android 端全局页面转场与底部导航交互动效优化

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`ADR-001`](../../../../../decisions/ADR-001-android-tech-stack-and-architecture.md) · [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`BUILD.md`](../../../../../development/BUILD.md)

## 1. 背景与问题定位

用户反馈客户端页面切换之间缺乏过渡动画、观感生硬。经全链路审查 UI 导航架构，定位到以下体验断点：
1. **根路由与二级页跳转零动画且丢失列表滚动位置**：`OmniMailAppRoot` 直接用 `if (route == RootTabs)` 硬切一级页与二级页，跳转邮件详情、设置子页、写信页及返回时瞬间闪变，且卸载重建后收件箱滚动位置归零。
2. **一级底栏 Tab 内容切换与胶囊指示器突变**：`OmniActiveTabPane` 使用裸 `when (selectedTab)` 硬切，`FloatingBottomDock` 激活胶囊背景无滑动位移与按压回弹反馈。
3. **详情页首帧空返回引发转场闪白隐患**：`MailDetailScreen` 与 `ContactDetailScreen` 在异步流首帧 `null` 时直接 `return`，配合转场动画会导致首帧透明或跳变。
4. **局部交互状态硬切**：首次接入 4 步向导（`OnboardingWizardScreen`）、双栏阅读器切换邮件、私密空间安全锁遮罩、底部 `UndoSnackbarBar`、分段筛选器与多选工具栏均缺少平滑过渡。

## 2. 完成内容

1. **统一动效令牌系统（`:core:designsystem/.../OmniMotion.kt`）**：
   - 基于 Material 3 Expressive 曲线（`EmphasizedDecelerate` / `EmphasizedAccelerate`）与临界阻尼弹簧，封装全 GPU 合成层属性（位移 / 缩放 / 透明度，零重排抖动）的语义化 `ContentTransform`：
     - **二级/三级层级推栈与退栈**（`MailDetail`、`SettingsSubpage`、`PeopleChat` 等）：水平共享轴推入（`+28% -> 0`）+ 底层 `-10%` 景深视差微缩，退栈按栈深 `targetContentZIndex` 原路丝滑滑出；
     - **模态创作与接入向导**（`Compose`、`Onboarding`）：垂直共享轴上浮（`+18% -> 0` + `0.96 -> 1.0` 微缩放），关闭时顺滑下沉；
     - **全局搜索**（`GlobalSearch`）：Z 轴焦点微缩展开与收起；
     - **一级 Tab 与 4 步接入向导**：按页签/步骤序号自动判定左右双向滑动；
     - **微交互修饰符 `omniClickableScale`**：提供统一的 GPU 图层弹簧按压微缩回弹反馈。
2. **栈状态保持与动画路由宿主（`OmniAnimatedNavigationHost.kt`）**：
   - 引入 `rememberSaveableStateHolder` 按路由栈深度槽位保持一级页与各级子页面的滚动位置，退栈动画结束后自动回收已弹出页面状态；
   - 统一封装 `AnimatedUndoBannerSlot` 底部上浮/收起动效、折叠屏双栏阅读器邮件切换微动效与 `BiometricVaultOverlay` 安全锁转场。
3. **底部悬浮导航坞滑块与局部微动效打磨**：
   - `FloatingBottomDock` 新增基于 `animateDpAsState` 的弹簧滑动胶囊滑块、激活图标微放与文字色渐变；将 `DualPaneNavigationRail` 拆分为独立组件文件并补齐过渡动效；
   - `MailDetailScreen` 接入内存 `seedMessage` 零延迟首帧透传与双语对照译文 `AnimatedVisibility` 展开收起动效；修复 `ContactDetailScreen` 首帧空返回；
   - `SegmentedFilterBar`、`AccountBrandPillsRow`、`SecondaryTopBar`、`UnifiedInboxScreen`（多选栏切换）与 `OnboardingWizardScreen`（4 步向导切换）全量接入平滑过渡，并将版本号升至 `0.1.0-alpha.4`（`versionCode = 4`）。

## 3. 验证结果

- **源码行数红线**：扫描 `android/` 下全部 127 个手写 `.kt`、`.kts`、`.xml` 文件，**0 个文件超过 200 行**。
- **单元测试与双包构建**：新增路由栈层级与 `targetContentZIndex` 单元测试，`:core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:assembleDebug :app:assembleRelease` 全量零错误通过（Debug 包 `30.41 MB`，已签名 R8 Release 包 `4.27 MB`）。
- **Android 15 模拟器（`OmniMail_Pixel_9_Pro_XL`）实机验收**：覆盖安装 `app-release.apk` 后逐一验证底部 4 个 Tab 滑动胶囊切换、邮件详情推入/返回与列表滚动位置保持、写信页模态上浮/收起及搜索焦点转场，全程 `AndroidRuntime:E` 与 `Choreographer:W` 告警均为 0。
