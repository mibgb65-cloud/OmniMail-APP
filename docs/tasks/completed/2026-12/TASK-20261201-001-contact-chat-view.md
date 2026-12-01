# TASK-20261201-001：联系人对话视图与聊天闭环（Issue #17）

- **状态**：`Completed`（一期核心、旗舰四栏视觉与二期深度交互均已提交，Windows 本地 Alpha 24 已构建）
- **日期**：`2026-12-01`
- **分支**：`feat/contact-chat-view`（基线 `origin/dev` `6325345`）
- **实现提交**：`b3f5304`（核心闭环）、`b9d6e53`（左栏导航与默认视图设置）、`2a1ab6e`（旗舰四栏视觉与官方图标）、`c4913f0`（`feat(mail): 支持对话收件箱直传附件定时发送、撤回重发与双语对照`）；本地 Alpha 安装包仅用于本地覆盖升级测试，不随 PR 上传或触发线上发版。
- **关联需求**：[GitHub Issue #17](https://github.com/mibgb65-cloud/OmniMail-APP/issues/17)
- **设计稿基准**：`OmniMail-redesign.fig` · `33 · 联系人对话视图与聊天闭环规范`（亮色 `1458410573:28` / `1458410573:777`，暗色 `1458410573:932` / `1458410573:1399`）

## 1. 实际完成改动

1. **SQLite `v13` 参与者物化索引、发件会话串联与队列状态补齐**：
   - 新增 `desktop/internal/storage/chat_participants_migration.go`（`v13`）与 `desktop/internal/outbox/queue_reply_thread.go`：发件入队时自动继承同账户 `thread_id`、`in_reply_to` 与 `references_json`。
   - 增强 `desktop/internal/outbox/queue_ops.go` 与 `desktop/internal/chatview/detail_suggest.go`：`UndoSend` / `SendNow` 兼容 `jobId` 与 `messageId`；`ChatBubbleDTO` 输出 `outboxJobId`、`outboxNotBeforeMs`、`outboxError`，并支持待发草稿附件实时回退渲染。
2. **正文引用与签名剥离引擎**：
   - 新增 `desktop/internal/mailproto/quote_stripper.go`（`StripQuotedMailBody`）：确定性剥离中英文引用引导行、`>` 引用行、HTML 引用容器与尾部移动签名。
3. **旗舰四栏对话界面与官方邮箱服务商图标对齐**：
   - 左一栏新增 `对话收件箱` 一级入口，常规设置支持默认邮件视图切换；全量接入 18 套官方高清 `ProviderIcon`、圆角悬浮会话卡片、VIP 常驻环、多邮箱身份聚合胶囊、双列矢量附件卡、Omni AI 待拍板清单与三列统计档案栏。
4. **二期深度交互打磨（胶囊直传/定时/原地润色 + 气泡撤回重发 + 双语快译 + 历史折叠键盘流）**：
   - **回复卡闭环**：新增 `useChatCapsuleMedia.ts`、`ChatCapsuleAttachmentsBar.tsx`、`ChatSchedulePopover.tsx` 与 `ChatComposerInlineAi.tsx`，支持直选本地附件、拖拽文件、`Ctrl+V` 粘贴截图自动命名、内联定时发送预设与 `DateTimePicker`，以及流式原地 AI 润色/拟稿一键替换或追加。
   - **发件气泡状态机**：新增 `useChatOutboxActions.ts` 并订阅 `omnimail:outbox:updated`，支持发件气泡实时倒计时 `撤回 (Ns)` 并回填至回复框继续修改、定时气泡 `立即发出 / 撤回重改`、失败气泡展示错误提示与 `一键重发`。
   - **双语对照、历史折叠与键盘流**：新增 `useChatTranslations.ts`（对接 SQLite 翻译缓存与流式翻译批次），支持单条来信气泡点击 `译` 即点即译与顶栏 `双语` 批量对照；长会话自动折叠早期话题为顶部归档横幅；支持 `J / K` 切会话、`R` 聚焦回复框、`Esc` 收起浮层。

## 2. 验证与限制

- `task verify` 全量通过：`gofmt`、`prettier --check`、`eslint`（0 错误）、`tsc --noEmit`、`vite build`、Node `162/162` 单测、Vitest `19/19` 套件 `37/37` 用例、`go vet ./...` 与 Go `27` 包全量单测（含新增 `chatview_outbox_test.go` 与 `ChatPhase2Polish.test.tsx`）全部通过。
- 全仓新增与修改手写源码及样式文件逐一核验均满足 `<= 200` 行门禁。
- 相关文档：[产品范围](../../../product/PRD.md) · [架构概览](../../../architecture/OVERVIEW.md) · [测试与质量门](../../../development/TESTING.md)。

## 3. Windows 本地更新包（2026-12-01）

- 从提交 `c4913f0` 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.24`；前端生产压缩构建、Windows amd64 纯 Go 编译和 NSIS 安装包打包均成功。
- 主工作区最新产物：`dist/release/v0.0.2-alpha.24/OmniMail-windows-Setup-v0.0.2.alpha.24.exe`（`8,151,200` 字节 / `7.77 MB`）；复核产品版本 `v0.0.2-alpha.24`、PE 数字版本 `0.0.2.24`。
- SHA-256：`f7a450749da327209279c57b62b4d14e29723369df6c8e83e3f3848b4bd7399c`；目标安装包与同目录 `SHA256SUMS.txt` 完全一致。
- 签名：沿用本机 `CN=OmniMail`（证书指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）。
- 未自动启动应用或安装程序。本地覆盖更新前建议先退出系统托盘中的旧版 OmniMail 进程。
