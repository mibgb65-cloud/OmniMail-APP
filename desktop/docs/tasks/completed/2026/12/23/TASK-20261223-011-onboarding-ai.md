# 首次配置三步引导与 AI 渠道预设

Completed

## 需求

参考用户截图，将新用户引导分为欢迎、连接邮箱、点亮 AI 三步。AI 渠道涵盖 Ollama、LM Studio、Magpie、CC Switch、Kettu、本地兼容网关，以及国内外常见模型服务，并显示渠道或模型图标。

## 实现

- 首次配置以三步进度组织流程。欢迎页介绍功能，邮箱页沿用账号连接并支持返回和失败重试，AI 页支持稍后设置。
- AI 服务按本地、国内和海外分组，提供渠道配置、模型选择或手动输入、连接测试及保存启用。预设包含 OpenAI、Anthropic Claude、Google Gemini、xAI、Mistral AI、OpenRouter、DeepSeek、通义千问、Kimi、智谱 GLM、豆包、硅基流动、Ollama、LM Studio、Magpie、CC Switch、Kettu 和自定义网关。
- 为服务商和常见模型加入图标与来源记录。LM Studio、Magpie、CC Switch 和 Ollama 使用本机预填端口。Kettu 端点由用户按本机设置填写。
- 同步桌面端产品、设计、架构文档和当前计划。

## 验证

- `task verify` 于 2026-12-23 退出码为 0。Prettier、ESLint、TypeScript 检查和前端开发构建通过，Vitest 126 个测试文件、321 项测试通过，`go vet ./...` 与 `go test ./...` 通过。
- 浏览器预览检查了邮箱连接失败恢复、步骤返回、渠道和模型选择、保存失败重试、AI 设置稍后处理、启用后进入工作台，并查看浅色、深色和 960×640 窗口布局。邮箱和 AI 接口使用模拟响应，未连接真实服务。
- 未创建 Git 提交。
