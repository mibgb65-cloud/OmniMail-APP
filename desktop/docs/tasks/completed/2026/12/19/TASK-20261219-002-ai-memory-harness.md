# Omni AI 长对话记忆与独立验收

- 状态：Completed
- 需求：参考国际主流 Agent Harness 的记忆设计，改进邮件问答记忆，并请独立 Agent 做 QA。
- 范围：桌面端 Omni AI 单封问答的上下文组织、记忆整理、召回与来源、本机预览和相应文档、测试。
- 现状：已有本机原始问答、近期窗口、滚动总结和模型选取历史编号。长回答中段、跨批次更正、可复核的状态及异常恢复需要进一步验证。
- 方案：保留按工作空间、邮件和共享范围隔离的原文。用有出处的结构化状态、受限的语义检索和本地回退构建上下文。复用现有模型与存储，限定自动整理的调用次数，展示可核对的来源。
- 验证：独立 QA 使用合成数据复现并复测；覆盖跨批次更正、长文中间事实、改写、无相关结果、异常回退、隔离与清空。执行 task verify，检查文件行数和文档链接。

## 实现与验证结果

- 参考会话压缩、结构化笔记与按需检索，在现有单封问答上增加可核对的用户原话、更新关系及上次引用的原文位置。复用当前模型和本机存储。参考 [OpenAI 会话记忆](https://cookbook.openai.com/examples/agents_sdk/session_memory)、[Anthropic 上下文工程](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)和 [OpenAI Harness 工程](https://openai.com/index/harness-engineering/)。
- 模拟模型覆盖跨语言追问、长文中段、单轮长消息、跨批次更正、重启回看、否定语义和无效引文。检查 1012 轮记录中模型候选以外的原文、上下文长度及短对话脱敏后的调用次数。
- 独立 QA 通过临时 Go overlay 验证 1000 轮的中段事实、共享范围收紧、非法 UTF-8、8000 字边界、重复请求、空回答、无关问题、跨邮件分页和整理超时回退。取消后立即清空原先 10 次中失败 5 次，改为等待已取消的操作退出，原场景连续复测 50 次全部通过。
- `task verify APP_BINARY=bin/omnimail-memory-check.exe` 通过，包含格式、静态检查、类型检查、前端开发构建、190 项 Node 测试、207 项 Vitest 测试、Go vet 和全包 Go 测试。另有 5 项 Go 竞态检测通过。隔离浏览器中验证中英文光暗主题、窄窗口和展开原文。
- 真实模型的提取和召回质量、原生桌面窗口尚未联调。改动保留在本地工作区，未提交或发布。
- 关联文档见[产品需求](../../../../../product/PRD.md)、[架构](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)和[测试说明](../../../../../development/TESTING.md)。
