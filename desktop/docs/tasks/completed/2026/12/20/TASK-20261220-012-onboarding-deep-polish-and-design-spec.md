# TASK-20261220-012：首次配置页深度打磨、协议弹窗联动同意与桌面端设计规范沉淀

- **状态**：Completed
- **日期**：2026-12-20
- **提交状态**：未创建 Git 提交（按协作规则，未明确要求时不提交）
- **范围**：`LegalDocModal` 联动同意闭环、首次配置页多轮独立视觉复核与 UX 同路径复查、桌面端设计规范文档 `desktop/docs/architecture/DESIGN_SPEC.md`

## 原始需求

执行上一轮交付建议的全部三项工作：
1. 深度打磨（对照上一轮问题清单复核视觉与 UX 走查，冲刺 `>= 9/10` 且无阻断问题）；
2. 联动打磨协议弹窗（从欢迎页打开条款弹窗时提供“同意并勾选”快捷确认）；
3. 沉淀桌面端设计规范文档并完成脚本/路径/变量核对。

## 实际改动

1. **协议弹窗联动同意闭环**：
   - `desktop/frontend/src/types/ui.ts`：`OverlayModal["legal-doc"]` 新增可选 `onAgree?: () => void`。
   - `desktop/frontend/src/components/overlays/OverlayRouter.tsx` 与 `desktop/frontend/src/components/onboarding/LegalDocModal.tsx`：透传 `onAgree`（弹窗内切换「用户协议 / 隐私政策」时保留），左侧文档切换改为 `.settings-choice` 中性分段控件以突出唯一主按钮；从欢迎页未勾选态打开时右侧展示「关闭 + 同意并勾选」，设置页「关于」入口及已勾选后重开保持原「我已知晓」按钮。
   - `desktop/frontend/src/components/onboarding/OnboardingScreen.tsx`、`desktop/frontend/src/i18n/zh/onboarding.ts`、`desktop/frontend/src/i18n/en/onboarding.ts`：接入 `markLegalAgreed`，同步新增双语键并对齐英文次级出口文案 `Open workspace`。
2. **深度打磨细节收口**：
   - `desktop/frontend/src/styles/pages.css`：取消报错红框负外边距使其与主列左右严丝合缝，默认静止态保持 `padding: 6px 0` 贴齐左纵轴、报错时平滑过渡为 `8px 10px`；为中文协议行、链接与行内报错统一启用 `font-feature-settings: "halt" 1` 消除书名号外多余空隙；次级出口增加克制下划线与 1px 竖线分隔符。
3. **桌面端设计规范沉淀**：
   - 新增 `desktop/docs/architecture/DESIGN_SPEC.md`（48 行，标注来源「用户确认」/「Agent 推断」，覆盖方向、品牌资产、语义角色、可用组件、样板页面、用户取舍与禁忌），并在 `desktop/docs/README.md` 登记入口。
4. **单测更新**：
   - 更新 `desktop/frontend/tests/onboarding-streamlined.test.mjs` 补充 `LegalDocModal` 联动同意断言。

## 验证结果

- **独立深度评审与复查**：
  - 独立 UX 同路径复核：上一轮 3 项问题（持久就地错误态与焦点移交、无底部 Toast 遮挡/堆叠、协议弹窗切页保持快捷同意且与设置页「关于」隔离）全部验证为 **已修通**，0 项新障碍。
  - 独立视觉复核（第 3 轮）：上一轮未闭环 3 项全部修好，独立评分达到 **9 / 10**（无阻断缺陷）；随后按终审备注补齐默认态复选框左轴齐平与浅色竖线对比度微调。
- **规范核对**：`DESIGN_SPEC.md` 共核验 22 处源码路径（0 缺失）、24 个 CSS 变量（0 缺失）。
- **工程门禁**：`prettier`、`eslint .`、`tsc --noEmit`、`vite build --minify false --mode development`、`node --experimental-strip-types --test`（190/190）与 `vitest run`（105 文件 / 252 用例）全部通过；所有改动源码文件均 `<= 200` 行。

## 未验证项

- 纯浏览器预览模式未覆盖 Wails 原生宿主冷启动落盘与外部浏览器拉起「官网在线版」；默认态复选框左轴最后 2 行微调在 9/10 终审后补齐，未再额外增开第 4 轮评审。
