# TASK-20261230-002 · 智能体消息展示上传图片

## 原始需求

codex 图片发送过去，消息里没显示图片。

## 范围

- 上传图片和文件的元数据随用户消息轮次保存，历史会话、刷新后和分支会话均可显示。
- 用户消息气泡内显示图片缩略图，点击打开全屏灯箱并支持同消息多图切换；非图片附件显示文件名标签。
- 覆盖 Codex、Claude、CodeBuddy / WorkBuddy、Antigravity 和 Omni AI 的用户消息。
- 不涉及 Android / iOS，不修改上传大小/格式限制，不创建 Git 提交，不启动应用。

## 当前行为（改动前）

- `buildCLIUploadTurn` 只把上传内容拼入执行提示并把图片传给模型，`BeginTurn` 只保存用户文字。
- Omni 的 `omni_uploads` 引用只存在于运行来源和进度中，未关联到用户消息。
- `AgentTurnList` 的用户气泡只渲染文字，因此发送后的消息和历史记录都看不到图片。

## 实现计划

1. 新增 SQLite v51 迁移，为 `agent_turns` 增加 `attachments_json`；扩展 DTO、读写查询和分支复制保留附件元数据。
2. CLI 上传准备返回附件元数据并写入用户轮次；Omni 提交时从已核验的上传来源生成附件元数据写入用户轮次。
3. 前端类型与映射增加附件字段，新增消息附件组件：图片缩略图可点击灯箱、多图切换，文件显示名称。
4. 更新绑定、测试和文档，验证后归档任务。

## 完成情况

1. 数据与持久化：新增 v51 迁移为 `agent_turns` 增加 `attachments_json`（默认 `[]`，按列存在性幂等）；`AgentTurnDTO` 增加 `attachments`，插入、历史查询和分支复制均保留；Wails 绑定已重新生成。
2. 提交链路：`prepareAgentUploads` 汇总上传文件的 ID、名称、MIME 与图片标记并写入 CLI 用户轮次；Omni 从已核验上传来源生成同样元数据写入用户轮次，重复提交与历史读取一致。
3. 前端展示：新增 `AgentTurnAttachments` 组件，用户气泡内显示图片缩略图（点击打开全屏灯箱并按同消息多图切换）和非图片文件标签；`mapTurn` 映射附件字段，样式复用上传预览并补充消息内布局。
4. 测试与文档：新增迁移测试、消息附件组件测试，扩展 CLI/Omni 持久化与分支复制测试；更新 ADR-011、架构总览、本地集成、测试说明和当前计划。

## 验证结果

- `gofmt -l .` 无输出，`go vet ./...` 通过，`go test ./... -count=1` 全部包通过（`services` 54.7s）。
- 前端 `pnpm typecheck`、`pnpm lint`、`pnpm test` 通过，`pnpm build:dev` 构建成功；改动前端文件通过 Prettier。
- 核查新增/修改源码文件均不超过 200 行。未启动桌面应用做实机验收，未创建 Git 提交。
