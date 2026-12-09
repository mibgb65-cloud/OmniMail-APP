# TASK-20261201-001：联系人对话视图与聊天闭环（Issue #17）

- **状态**：`Completed`（一期核心、旗舰四栏视觉、二期深度交互与三期真实邮箱富媒体/分类体验优化均已提交，Windows 本地 Alpha 25 已构建）
- **日期**：`2026-12-01`
- **分支**：`feat/contact-chat-view`（基线 `origin/dev` `6325345`）
- **实现提交**：`b3f5304`（核心闭环）、`b9d6e53`（左栏导航与默认视图设置）、`2a1ab6e`（旗舰四栏视觉与官方图标）、`c4913f0`（直传附件定时发送、撤回重发与双语对照）、`9c284b2`（`feat(mail): 优化对话收件箱电子报富媒体渲染、外链图片解锁与智能分类`）；本地 Alpha 安装包仅用于本地覆盖升级测试，不随 PR 上传或触发线上发版。
- **关联需求**：[GitHub Issue #17](https://github.com/mibgb65-cloud/OmniMail-APP/issues/17)
- **设计稿基准**：`OmniMail-redesign.fig` · `33 · 联系人对话视图与聊天闭环规范`（亮色 `1458410573:28` / `1458410573:777`，暗色 `1458410573:932` / `1458410573:1399`）

## 1. 实际完成改动

1. **SQLite `v13` 参与者物化索引、发件会话串联与队列状态补齐**：
   - 新增 `desktop/internal/storage/chat_participants_migration.go`（`v13`）与 `desktop/internal/outbox/queue_reply_thread.go`：发件入队时自动继承同账户 `thread_id`、`in_reply_to` 与 `references_json`。
   - 增强 `desktop/internal/outbox/queue_ops.go` 与 `desktop/internal/chatview/detail_suggest.go`：`UndoSend` / `SendNow` 兼容 `jobId` 与 `messageId`；`ChatBubbleDTO` 输出 `outboxJobId`、`outboxNotBeforeMs`、`outboxError`，并支持待发草稿附件实时回退渲染。
2. **正文引用剥离、HTML 源码摘要净化与 URL 尖括号收敛**：
   - 新增 `desktop/internal/mailproto/quote_stripper.go`（`StripQuotedMailBody`）与 `desktop/internal/chatview/automated.go`（`cleanChatParagraphLine` / `cleanChatPreview`）：确定性剥离中英文引用块与签名档，过滤 `<!doctype html>` 泄漏并收敛 `<https://...>` 裸链噪声。
3. **旗舰四栏对话界面与官方邮箱服务商图标对齐**：
   - 左一栏新增 `对话收件箱` 一级入口，常规设置支持默认邮件视图切换；全量接入 18 套官方高清 `ProviderIcon`、圆角悬浮会话卡片、VIP 常驻环、多邮箱身份聚合胶囊、双列矢量附件卡、Omni AI 待拍板清单与三列统计档案栏。
4. **二期深度交互打磨（胶囊直传/定时/原地润色 + 气泡撤回重发 + 双语快译 + 历史折叠键盘流）**：
   - 新增 `useChatCapsuleMedia.ts`、`useChatOutboxActions.ts`、`useChatTranslations.ts` 及配套气泡/胶囊子组件，支持直选附件、拖拽文件、`Ctrl+V` 截图粘贴、内联定时发送、原地流式 AI 润色、倒计时撤回回填、失败一键重发与外语即点即译。
5. **三期真实多邮箱体验打磨（富媒体自适应渲染 + 外链图片原地解锁 + 订阅智能隔离与分类覆写 + 紧凑底栏与长话题折叠）**：
   - **富媒体图文气泡与外链图片一键显示**：新增 `ChatBubbleBodyContent.tsx` 与 `useChatRichControls.ts`，对含图片/表格排版或通知订阅类来信自动默认启用 Shadow DOM `SafeMailHtmlView`（接入大图灯箱、安全外链守卫与原地双语文本节点翻译），右上角支持 `图文 / 纯文本` 切换；当外链图片因隐私拦截未展示时，气泡内联呈现 `显示图片` 横幅并调用 `AllowRemoteImages` 原地解锁；纯文本模式自动可点击化 URL 与邮箱链接。
   - **精准真人/订阅分类与一键手动覆写**：增强 `isAutomatedMailSignal`（覆盖 `List-Unsubscribe`、`Precedence: bulk`、营销/账单子域名与正文退订页脚）并保留双向往来及 VIP 真人保护；新增 `chat_peer_overrides` 持久化表与 `SetChatPeerCategory` 接口，顶栏支持 `归入通知 / 移入真人` 一键手动迁移。
   - **消除 AI 待拍板误报、订阅紧凑底栏与右侧长话题折叠**：提取问号问题前先剥离 URL 查询串（如 `?tab=release-notes`）、排除 `Need help? / unsubscribe / →` 导读行并跳过超 16 段电子报；`通知订阅` 会话底部默认收敛为单行只读状态栏（按需点击 `撰写回复` 展开胶囊框）；右侧关联邮件话题超过 6 条时默认展示最新 6 条并提供 `展开全部 ({count}) / 收起话题` 切换。

## 2. 验证与限制

- `task verify` 全量通过：`gofmt`、`prettier --check`、`eslint`（0 错误）、`tsc --noEmit`、`vite build`、Node `162/162` 单测、Vitest `20/20` 套件 `38/38` 用例、`go vet ./...` 与 Go `27` 包全量单测（含新增 `chatview_realworld_test.go` 与 `ChatRealWorldFeed.test.tsx`）全部通过。
- 全仓新增与修改手写源码及样式文件逐一核验均满足 `<= 200` 行门禁。
- 相关文档：[产品范围](../../../../../product/PRD.md) · [架构概览](../../../../../architecture/OVERVIEW.md) · [测试与质量门](../../../../../development/TESTING.md)。

## 3. Windows 本地更新包（2026-12-01）

- 从提交 `9c284b2` 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.25`；前端生产压缩构建、Windows amd64 纯 Go 编译和 NSIS 安装包打包均成功。
- 主工作区最新产物：`dist/release/v0.0.2-alpha.25/OmniMail-windows-Setup-v0.0.2.alpha.25.exe`（`8,157,368` 字节 / `7.78 MB`）；复核产品版本 `v0.0.2-alpha.25`、PE 数字版本 `0.0.2.25`。
- SHA-256：`2e230d4cfc6be8df8a6c20f1e54d57e3f2735309a8c4d8ad759d9da24dd1bd86`；目标安装包与同目录 `SHA256SUMS.txt` 完全一致。
- 签名：沿用本机 `CN=OmniMail`（证书指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）。
- 未自动启动应用或安装程序。本地覆盖更新前建议先退出系统托盘中的旧版 OmniMail 进程。
