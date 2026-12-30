# Omni AI 会话连续上下文

- 状态为 Completed，日期为 2026-12-29，改动尚未提交。
- 原始需求为参考 Codex CLI 的线程与记忆方式，让 Omni AI 在同一会话内自动延续上文，避免手动“回顾上次邮件任务”工具导致的记忆错乱、额外模型往返和连贯任务不流畅。
- 原先每次提交都是独立运行：历史只按包含选中资料、确认设置的完整请求范围过滤，模型要主动调用 `recall_mail_task` 才能取回编号映射和任务指针；工具读取过的任务因临时授权标记不会留在会话记忆里。

## 实现

- 提交时自动复核同会话上一任务：关联结果直接带入脱敏的旧编号到本次编号映射、优先核对编号、最近具体要求和翻页状态，模型不再调用关联工具。界面自动附带的当前邮件标注为用户未主动指定，明确选择的资料优先；来源撤权、失效或目标变化时不再关联。
- 会话记忆与单次请求范围分离：记忆按模型目标、共享设置、知识目录、资料库文件标识和版本及记忆开关隔离，切换选中邮件或手动/全自动确认模式后仍连续；本轮未选资料库文件时继承会话最近绑定的文件并复核当前版本。临时扩大授权、敏感、语义排除、已清空或仅部分完成的结果继续排除在常规历史之外。检查点记录 `MemoryScope`，已清空记录仍不可恢复。
- 焦点按显式编号、点名主题和上一轮引用、已打开或已确认选择推断；多封候选或模型请求选择邮件时沿用本地候选确认卡，候选主题和收信时间不进入模型输入；目标冲突时先澄清或停止。自由补充会清空旧焦点并交回模型结合最新回答理解。
- 移除 `recall_mail_task` 的后端工具声明、执行分支、参数与旧提示，以及前端步骤文案和中英文 i18n 条目；保留旧版超时续接的只读重查和撤销校验。
- 同步更新 [会话与确认](../../../../../decisions/ADR-009-omni-agent.md)、[执行模式](../../../../../decisions/ADR-011-omni-approval-modes.md)、[产品范围](../../../../../product/PRD.md)、[使用说明](../../../../../development/LOCAL_INTEGRATIONS.md)、[测试说明](../../../../../development/TESTING.md) 与 [当前状态](../../../../../plans/CURRENT.md)。

## 验证

- `go test ./services -run '^TestOmni' -count=1` 与 `go test ./... -count=1` 全部通过；调整并补充了 `TestOmniSearchFollowup`、`TestOmniCitedMailFollowup`、`TestOmniMailChoice`、`TestOmniFollowupMailJump`、`TestOmniConversationMemoryAcrossScopes`、`TestOmniTemporaryRunExcludedFromMemory`、`TestOmniKnowledgeScopeContinuesAndInvalidates`、`TestMemoryScopeTracksKnowledgeVersion`、`TestExplicitMailRefs` 等用例。
- `go vet ./...`、`go build`、Wails 绑定生成、前端 Prettier、ESLint、开发构建和前端测试（129 个文件、334 项）通过。
- 根目录 `task verify` 因本机 Corepack 在 `pnpm --dir frontend` 时使用 pnpm 11.25.0 与项目声明的 12.6.0 不一致而在 `setup` 阶段退出；随后从 `desktop/frontend` 使用项目 pnpm 12.6.0 逐项执行等价检查均通过。
- 改动及新增的手写源码与测试文件均不超过 200 行。未启动桌面应用，未提交 Git。
