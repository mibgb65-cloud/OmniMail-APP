# OmniMail 桌面端文档

本目录维护桌面端（`desktop/`）的文档，反映实际实现状态；需求、当前进展、历史记录分别维护，不把计划写成已实现功能。安卓端与 iOS 端文档分别位于 [`android/docs/`](../../android/docs/README.md) 与 [`ios/docs/`](../../ios/docs/README.md)。

| 想了解 | 入口 |
| --- | --- |
| 产品范围、已实现与未实现能力 | [产品范围](product/PRD.md) |
| 组合条件、关联收件规则、事件目录与操作 | [收件规则与自动化](product/AUTOMATION.md) |
| 目录及 React → Wails → Go 调用边界 | [架构](architecture/OVERVIEW.md) |
| 桌面端视觉方向、语义令牌与组件规范 | [设计规范](architecture/DESIGN_SPEC.md) |
| 依赖版本和新增依赖原则 | [技术栈](architecture/TECH_STACK.md) |
| 安装、热更新、开发 EXE | [构建与启动](development/BUILD.md) |
| 连接本机 MCP 或通过脚本读取邮件 | [本地集成与 HTTP API](development/LOCAL_INTEGRATIONS.md) |
| 编码、测试和提交 | [编码](development/CODING_RULES.md) · [测试](development/TESTING.md) · [Git](development/GIT_WORKFLOW.md) |
| 正在推进什么 | [当前状态](plans/CURRENT.md) |
| 各版本更新说明与发版规范 | [版本更新文档](releases/README.md) |
| 如何开始和归档任务 | [任务流程](tasks/README.md) |
| 为什么做出架构选择 | [架构决策](decisions/README.md) |

有代码、命令或行为变更时同步更新负责描述它的文档。当前状态只保留摘要；具体实现和验证证据放在任务记录里。
