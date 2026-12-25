# TASK-20261220-011：重设计桌面端首次启动配置主页面

- **状态**：Completed
- **日期**：2026-12-20
- **提交状态**：未创建 Git 提交（按协作规则，未明确要求时不提交）
- **范围**：桌面端首次启动引导页（`OnboardingScreen` 及配套样式、双语词条与单测）

## 原始需求

重新设计第一次配置的主页面，符合主流桌面平台的首次启动 UI 设计规范，去掉冗余及不适合展示给普通用户的描述，完成后展示修改后的界面。

## 实际改动

1. **居中单栏主流桌面首屏重构**（`desktop/frontend/src/components/onboarding/OnboardingScreen.tsx`）：
   - 移除双栏营销布局、左侧版本号胶囊与 3 张功能宣传卡、绿色 `%LOCALAPPDATA%` 路径与“仅供查看”状态条、顶部冗余品牌栏与右上角“开始使用”按钮，以及底部重复的“可在设置中更改”说明。
   - 保留无边框拖拽顶栏与 Windows 11 右上角贴边三键 / macOS 左侧红绿灯避让、官方 `BrandLogo`、`completeInitialSetup(dataDir)` 持久化，以及三个核心出口（主按钮「添加首个邮箱」，次操作「手动配置 IMAP / SMTP · 先进入工作台」）。
   - 未勾选协议触发任意入口时，改用复选框行内持久错误警示（`role="alert"` + 高对比度警示文案 + 轻抖动提示）并自动将键盘焦点移至复选框（按空格即可勾选），避免底部 Toast 在 `960×640` 紧凑视口遮挡次操作行或重复堆叠。
2. **可视化三态外观预览与分段语言切换**（`desktop/frontend/src/components/onboarding/OnboardingAppearancePicker.tsx`）：
   - 用浅色 / 深色 / 跟随系统三张微缩三栏邮件工作台预览卡替代下拉框，「跟随系统」按列缝 `55.5%` 切分浅深两区，去除平台违和的三圆点，采用跨平台中性标题条。
   - 语言选择改为 `简体中文 / English` 两段式分段切换，深色模式对齐「深槽浅滑块」层级并提升深色卡片轮廓与协议链接对比度。
3. **样式、双语与清理**：
   - 拆分样式至 `pages.css`（179 行）、`onboarding-theme-cards.css`（183 行）、`onboarding-theme-preview.css`（176 行），同步更新 `groups/directory.css`、`responsive.css` 与 `windows.css`。
   - 精简 `src/i18n/zh/onboarding.ts` 与 `src/i18n/en/onboarding.ts`，删除废弃的 `OnboardingHero.tsx` 与 `OnboardingInitCard.tsx`。
   - 更新 `desktop/frontend/tests/onboarding-streamlined.test.mjs` 对齐新结构与双语对称断言。

## 验证结果

- **源码行数门禁**：所有修改与新增手写源码文件均 `<= 200` 行。
- **格式 / Lint / 类型 / 构建 / 单测**：
  - `prettier --check`：通过
  - `eslint .`：通过（0 错误）
  - `tsc --noEmit`：通过
  - `vite build --minify false --mode development`：通过
  - `node --experimental-strip-types --test`：190/190 通过（含更新后的 `onboarding-streamlined.test.mjs` 3/3）
  - `vitest run`：105 个测试文件 / 252 个用例全部通过
- **真实浏览器多态截图与独立双盲评审**：
  - 覆盖 `1440×900`（浅色默认、深色、English、未勾选行内校验态与空格修复态）及 `960×640`（最小桌面窗口校验态），`shoot.mjs` 可读性/对比度/横向溢出/边框分组检查全部 0 告警。
  - 完成一轮独立视觉评审（初评 8/10）与独立轻量 UX 走查，按清单修复就地协议校验与焦点转移、深色态对比度与分段层级、跟随系统切缝位置、次操作可点击层级及中文排印细节后复检清零。

## 未验证项

- 本次验证基于本地浏览器预览模式（未启动 Wails 原生桌面宿主），Windows / macOS 原生窗口拖拽、缩放及冷启动自动进入欢迎页落盘未在真实打包程序中复测。
