# TASK-20261203-004：统一本地接入密钥弹窗与设置页样式

- 状态：Completed（本地 Alpha 交付，不推送）
- 需求：根据 Alpha 27 的截图，把新建／编辑 MCP 与 HTTP API 密钥弹窗调整为 OmniMail 设置页风格。
- 范围：三段设置卡片、账号选择状态、权限开关、输入和底部操作。修正三选一旧文案；不改授权、存储或协议。
- 验证：前端行为测试、`task verify`；如预览可用，检查浅色、深色、窄宽及滚动。

## 实现与验证

- 复用设置页卡片、开关、文本框及自定义下拉框，统一「接入方式」「邮箱范围」「操作权限」的层级。账号列表提供已选数、服务商图标与搜索；窄宽下改为单列。
- 修正权限可独立开启的文案、补齐未选邮箱／权限时的提交提示；保留 MCP 和 HTTP API 原有授权边界。同步更新[本地集成与 HTTP API](../../../../../development/LOCAL_INTEGRATIONS.md)。
- 弹窗行为测试与 `task verify` 通过（Node 172 项、Vitest 71 项、Go vet/测试、Windows 开发构建）。覆盖下拉框 Escape、邮箱地址筛选、显式全选、独立授权及 HTTP API 只读表单。原有 `McpSettingsTab` Hook 依赖警告仍在。
- 当前 BrowserOS Neo 未连接；未启动桌面应用，也未做真实窗口的浅色、深色及窄宽视觉回归。

## 本地 Alpha 交付

- 安装包对应 UI 提交 `d5356915e71f7bf5739e6f22cc36fbb49984dae6`。`task package:windows:alpha VERSION=v0.0.2-alpha.28` 通过。
- 产物：`dist/release/v0.0.2-alpha.28/OmniMail-windows-Setup-v0.0.2.alpha.28.exe`（8,571,160 字节），PE 数字版本 `0.0.2.28`。
- 独立计算的 SHA-256 与同目录 `SHA256SUMS.txt` 一致：`598b66118ea06cfdcec196b66e44ff44c2495dd13b1388a09f24ea9d72f47a31`。签名沿用 Alpha 27 的 `CN=OmniMail` 自签名证书；本机报告证书链根不受信任，未更改信任设置。
- 未替换 Alpha 27 安装包、未运行安装器、未推送、未打标签或线上发布。本地更新后可在「设置 → MCP 与 API → 新建密钥」查看新版弹窗。
