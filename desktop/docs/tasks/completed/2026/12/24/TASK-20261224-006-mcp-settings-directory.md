# 精简设置页外部接口目录

状态：Completed

## 需求与现状

「设置 → MCP 与 API → 外部客户端」在密钥列表下方固定展示「可授权接口」目录，内容与新建或编辑密钥时的权限及接口说明重复，占用设置页空间。

## 范围与方案

- 外部客户端页只保留密钥列表及每把密钥的「查看接口与用途」，移除页面底部的外部接口目录。
- 「内置智能体」页的权限与接口目录、运行方式切换及搜索说明保留；目录组件收敛为内置智能体专用。
- 清理仅服务于外部目录的中英文文案与设置搜索关键词，并更新相关说明文档与回归断言。

## 实际改动

- `McpSettingsTab.tsx`：外部客户端分区只渲染密钥卡片；内置智能体分区直接使用权限目录。
- `AccessDirectory.tsx`：移除外部目录的 MCP/HTTP API 切换与提示分支，保留侧栏会话/后台自动化切换、策略说明和搜索。
- `access.ts`（中英文）与 `settingsTopics.ts`：删除可授权接口、接口类型、目录说明和 HTTP API 提示文案；设置搜索词按分区调整。
- `mcp-settings.spec.tsx`、`mcp-access.spec.tsx`：断言外部客户端页不再出现目录，内置智能体目录保留搜索与详细说明。
- `LOCAL_INTEGRATIONS.md`：更新查看权限和接口的操作说明。

## 验证结果

- 定向测试：`spec/mcp-settings.spec.tsx`、`spec/mcp-access.spec.tsx` 共 10 项通过。
- 前端：TypeScript 类型检查、变更文件 ESLint、Prettier 检查、开发构建及全量 Vitest 322 项通过。
- Go：`go vet ./...`、开发构建及 `go test ./...` 通过。
- `task verify` 的 `setup` 因本机 pnpm 11.25 与项目声明的 12.6.0 不一致失败，其余步骤逐项单独执行并通过；前端 Prettier 全量检查在 `desktop/frontend` 目录直接运行通过。
- 未在真实桌面窗口中做界面目测，界面行为由组件测试覆盖。
- 未创建 Git 提交。
