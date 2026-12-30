# TASK-20261224-011：Codex API provider 无账号接入

状态：Completed · 2026-12-24

## 原始需求

用户反馈 Codex CLI 没有 OpenAI 账号时，使用 API 接入仍被侧栏要求登录。用户补充说明 Magpie 是 Codex 自身配置的中转，不是 Omni AI 的 Magpie provider。

## 范围与方案

- 沿用 Codex CLI 自己生效的模型、provider 和 API 凭据，不从 Omni AI 模型设置读取 provider 或密钥。
- 覆盖无需 OpenAI 登录的 Responses provider，以及 Codex 配置中使用 Bearer 凭据的 Magpie 等中转。
- 复用本机凭据时保留 CODEX_HOME 并传递存在的 OPENAI_API_KEY。隔离凭据模式不继承本机 API 密钥环境变量。
- API provider 显示为可用并提供 Codex 模型目录，不显示账号登录拦截或 Codex 订阅额度。

## 验证计划

- 进程协议测试覆盖无账号 Responses provider、已选和未选 Magpie Bearer provider、环境 API Key、隔离环境和未配置 API 的状态。
- 运行受影响 Go 测试、task verify、git diff --check 和手写源码行数检查。

## 实现结果

- 探测结合 account/read 的 requiresOpenaiAuth 与 config/read 中当前 provider 的 Responses 配置。已选 provider 的 Bearer 凭据可在无账号时进入 API 接入状态。
- 复用本机凭据时传递 Codex Home 和 OPENAI_API_KEY，隔离模式不继承本机密钥。
- 侧栏与设置页显示 API 接入状态并隐藏账号订阅额度。模型仍由 Codex CLI 的 model/list 提供。
- 本机 Magpie 的 /v1/responses 路由以无效、无推理请求返回 Responses 参数校验结果。真实模型生成未执行。
- 完整 task verify 使用锁定的 pnpm 12.6.0 通过，覆盖格式、Lint、类型检查、前端测试、go vet、Go 测试及开发构建。随后补充 API Key 诊断脱敏及未选 Magpie provider 回归测试，受影响 Go 测试共 310 项通过。
- 已执行 git diff --check 并归档任务。新增手写 Go 文件均低于 200 行。
