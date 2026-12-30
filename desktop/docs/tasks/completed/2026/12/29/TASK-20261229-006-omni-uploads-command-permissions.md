# TASK-20261229-006 · Omni AI 上传附件/图片与命令行高级权限

## 原始需求

为 Omni AI 增加上传本地附件和图片的功能，并支持命令行操作等高级权限。

## 范围

- 桌面端 Omni AI 侧栏输入框支持选择本地文档、图片，作为本轮资料发送给模型；图片通过多模态请求传给支持的服务。
- 新增工作空间级「命令行与高级权限」开关（默认关闭），开启后 Omni AI 可使用 `run_command` 在本机执行命令。命令即使在全自动模式下也必须逐次确认；后台自动化、快捷技能和只读续接不提供该工具。
- 更新相关设置持久化、Omni 授权范围校验、审批界面文案、ADR/集成文档与测试。
- 不涉及 Android / iOS 端，不创建 Git 提交，不启动应用或构建发布包。

## 当前行为（改动前）

- Omni AI 的已选资料只支持邮件、草稿、附件、日程、联系人和资料库文件；侧栏没有本地文件选择入口。
- AI 请求只发送文本，三个模型协议适配器均无图片输入字段。
- Omni AI 没有本机命令执行工具，设置中也没有高级权限开关。

## 实现概要

1. 数据与设置：新增 `omni_uploads` 元数据表（v50 迁移）与资料目录 `omni-uploads/`；新增 `omniAdvancedPermissions` 设置、默认值、补丁应用与授权范围校验。
2. 上传链路：`AgentService` 提供 `PickOmniUploads` / `StageOmniUploads`，校验路径、扩展名、单文件 20 MiB、批次数并复制到工作空间目录；引用类型 `upload` 贯通前端资料选择、工作区快照与 `bindOmniWorkspace`。单轮最多 8 个文件、其中 4 张图片。
3. 读取与多模态：Omni 来源支持 `upload` 版本校验、文本提取与图片读取；`ai.AgentRequest` 增加图片字段并适配 OpenAI 兼容 / Claude / Gemini 请求体；前端在 Omni 输入区提供回形针上传按钮与文件标签。工具模式先由 `read_selected_mail` 授权读取，再发送文字或图片；文本模式随首次请求附带。
4. 命令行工具：新增 `run_command` 内置工具与参数校验，受高级权限开关控制；执行时限制超时（1–120 秒）与输出（32 KiB）、终止子进程树；审批逻辑强制逐次确认并写入系统提示，后台自动化、快捷技能和只读续接排除。
5. 测试与文档：补充设置、迁移、上传读取、图片请求体、命令审批/执行与前端入口测试；更新 ADR-011、集成/测试文档与计划状态。

## 实际改动

- 后端：`internal/config`（设置与范围）、`internal/storage/omni_uploads_v50.go`（v50 迁移）、`services/agent_omni_upload*.go`（上传暂存）、`internal/vision/render.go`（图片缩放编码）、`internal/ai/agent_model.go` 及三协议适配器（多模态）、`internal/omniagent/*`（上传读取、`run_command`、审批与提示）、`internal/mcpserver/workspace_references.go`。
- 前端：`components/ai/omni/OmniUploadButton.tsx`、`useOmniUploads.ts`、`OmniSetup.tsx`（高级权限开关）、`AgentComposerBox.tsx`、`references/targets.ts`、`services/agentApi.ts`、`types/agent.ts`、`state/useAgentConfigActions.ts`、设置映射与中英文文案。
- 文档：`docs/decisions/ADR-011-omni-approval-modes.md`、`docs/development/LOCAL_INTEGRATIONS.md`、`docs/development/TESTING.md`、`docs/plans/CURRENT.md`。
- 绑定：已用 `wails3 generate bindings -ts -i -f "-tags=bindings" .` 生成 `PickOmniUploads`、`StageOmniUploads` 及设置字段类型。

## 验证结果

- `go test ./... -count=1` 通过（含新增 `TestRunCommandAllowsOnlyInteractiveAdvancedMode`、`TestOmniRunCommand*`、`TestOmniUpload*`、`TestAgentImagePayloads`、`TestValidateUploadLimits` 等）。
- `go vet ./...` 通过，修改的 Go 文件经 `gofmt` 检查。
- `cd frontend && pnpm typecheck && pnpm lint && pnpm test` 通过（Node 测试与 Vitest 130 个文件 / 336 项测试，含新增上传按钮与高级权限开关测试）。
- 手工检查修改文件均不超过 200 行（`context.go` 194 行、`sources.go` 197 行、`AgentComposerBox.tsx` 197 行）。

## 未验证事项

- 未在桌面应用窗口中实际点击原生文件选择器、未连接真实多模态模型服务验证图片识别；测试使用本地假模型与 `cmd.exe` 回显命令验证请求体、审批与执行链路。
- 未执行 `task verify`：本机 Corepack 解析的 pnpm 版本与前端要求的 pnpm 12.6.0 不一致，已用等价 Go 与前端命令逐项验证。
- 未创建 Git 提交，未启动应用，未构建发布包。

## 关联文档

- [ADR-011 执行模式](../../../../../decisions/ADR-011-omni-approval-modes.md)
- [本地集成说明](../../../../../development/LOCAL_INTEGRATIONS.md)
- [测试说明](../../../../../development/TESTING.md)
