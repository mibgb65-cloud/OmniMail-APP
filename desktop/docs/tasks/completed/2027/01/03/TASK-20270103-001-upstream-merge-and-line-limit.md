# 合并上游 dev 并整理超过 200 行的手写源码

- 日期为 2027-01-03，状态为 Completed。
- 原始需求为推送 dev 分支并向原项目 dev 分支提交 PR。上游在 12/30 合并后续进展至 `36a0d4e5`（#151–#157），与本分支存在 8 个重叠文件。

## 冲突解决

- `README.md`、`README.zh-CN.md`：采用上游中英双语重写（默认英文），在两份构建说明中同步补充 Windows 开发版输出 `desktop/bin/omnimail-dev.exe`。
- `OnboardingScreen.tsx`、`SetupLayout.tsx`：采用上游滑片转场架构（`useStepTransition`、`SetupStage`、`SetupStepLayer`、`OnboardingTopBar`），将本分支本机导入接入为第 3 步，AI 设置顺延为第 4 步；进度条与步数文案使用 4 步，`AiStep` 面板步号为 4。
- `useEffort.ts`、`agentCopilot` 文案、`model_discovery.go`、`agent_service_turns.go` 等自动合并后核对双方改动均保留；`onboarding-step-transition.spec.tsx` 适配为 4 步流程并桩化导入步骤。

## 行数规范拆分

- 弹窗发丝下划线输入规则从 `modals.css` 拆为 `modal-inputs.css`，在 `overlays.css` 原位置引入；标签编辑浮层输入样式并入 `label-popover.css`。
- 输入框模型与思考强度控件拆出 `AgentComposerModelControls.tsx`。
- 精简 `omni-session-lifetime.spec.tsx` 与 `onboarding-step-transition.spec.tsx` 的重复样板；本 PR 涉及的手写源码文件均不超过 200 行。

## 验证结果

- `pnpm typecheck`、`pnpm lint`、改动文件 `prettier --check`、`vite build` 通过；`pnpm test` 的 Node 测试与 Vitest 145 个文件 380 项全部通过。
- `go vet ./...`、`go test ./...`、`go build ./...` 通过。
- 根目录 `task verify` 的 `setup` 步骤仍受本机 Corepack 全局 pnpm 11.25.0 与项目 12.6.0 不一致影响，改为等价分项验证。

## 提交

- 合并：`ef3183c9`（Merge upstream/dev）；规范拆分：`ce763d42`。
