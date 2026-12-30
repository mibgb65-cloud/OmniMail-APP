# TASK-20261229-007 · Codex 与其他本机智能体附件/图片与命令行权限

## 原始需求

Codex 和其他智能体（Claude、CodeBuddy / WorkBuddy、Antigravity）也实现与 Omni AI 相同的上传附件/图片和命令行高级权限。

## 范围

- 桌面端所有智能体输入框均显示上传按钮，可将本地文档与图片作为本轮资料；单轮最多 8 个文件、其中 4 张图片，单文件不超过 20 MiB。
- 文档内容按与 Omni AI 相同的规则提取并附带，图片按各 CLI 协议传入：Codex 使用 `localImage`，Claude / CodeBuddy 使用 stream-json 图片内容块，Antigravity 使用 ACP `image` 内容块。
- 共享工作空间级「命令行与高级权限」设置，默认关闭。关闭时本机智能体不得执行命令；开启后 Codex 启用 shell 工具并走 `item/commandExecution/requestApproval` 逐次确认，Claude / CodeBuddy / Antigravity 的 Bash / shell 工具也需逐次确认，且不使用本会话授权缓存。后台自动化不可使用。
- 更新设置界面、测试与文档；不涉及 Android / iOS，不创建 Git 提交，不启动应用或构建发布包。

## 实现计划

1. 抽出共享上传读取包 `internal/agentupload`，统一文件打开、版本哈希、文字提取、图片渲染与数量限制，供 Omni 与本机智能体复用。
2. 非 Omni 会话发送前解析 `upload` 引用，校验版本与上限，提取文字并携带图片附件；CLI 各驱动按协议发送图片内容。
3. 将「命令行与高级权限」开关移到共享设置区域；权限门增加策略：关闭时硬拦截命令工具，开启时逐次确认且不记住本会话授权。
4. Codex 开启高级权限时取消 `--disable shell_tool`，线程使用 `danger-full-access` + `untrusted` + `approvalsReviewer=user`，正确处理审批请求；各 CLI 系统提示按开关说明命令权限。
5. 补充 Go 与前端测试，更新 ADR/集成/测试文档并归档任务。

## 完成情况

- 抽出 `internal/agentupload` 统一上传校验、版本哈希、文档提取与图片渲染，Omni AI 与本机智能体复用；上传目录与 `omni_uploads` 表沿用既有名称。
- 新增非 Omni 上传解析 `services/agent_upload_prompt.go`：校验上限与文件版本，提取文字并渲染图片，从工作空间引用中剥离 `upload` 项；补充指令拒绝追加附件。
- Codex / Claude / CodeBuddy / Antigravity 分别通过 `localImage`、stream-json 图片块和 ACP `image` 块携带图片，并接入共享高级权限策略。
- 权限门按开关硬拦截或逐条确认命令工具；`perCommand` 跳过并禁用会话授权缓存，前端隐藏「本会话允许」。后台自动化强制关闭高级权限。
- 前端上传按钮对全部智能体可见，「命令行与高级权限」开关移至共享本地智能体设置卡；补充 Go 测试并更新 ADR、使用说明、测试文档与当前状态。

## 验证

- `gofmt` 检查通过；`go vet ./...` 通过；`go test ./... -count=1` 全部通过。
- 前端 `pnpm typecheck`、`pnpm lint`、`pnpm test`（130 个测试文件、336 个用例）与 `pnpm exec vite build` 通过；改动文件通过 Prettier 检查。
- 未启动应用做真实 CLI 交互人工验收，未创建 Git 提交。
