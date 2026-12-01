# TASK-20261201-001：联系人对话视图与聊天闭环（Issue #17）

- **状态**：`Completed`（旗舰四栏视觉优化已提交、自动化验证通过、Windows 本地 Alpha 23 已构建）
- **日期**：`2026-12-01`
- **分支**：`feat/contact-chat-view`（基线 `origin/dev` `6325345`）
- **实现提交**：`b3f5304`（`feat(mail): 支持联系人对话视图与聊天回复闭环`）、`b9d6e53`（`refactor(ui): 将对话视图入口移至左栏一级导航并支持常规设置默认视图`）、`2a1ab6e`（`style(ui): 对齐对话收件箱旗舰四栏视觉规范与官方服务商图标`）；本地 Alpha 安装包仅用于本地覆盖升级测试，不随 PR 上传或触发线上发版。
- **关联需求**：[GitHub Issue #17](https://github.com/mibgb65-cloud/OmniMail-APP/issues/17)
- **设计稿基准**：`OmniMail-redesign.fig` · `33 · 联系人对话视图与聊天闭环规范`（亮色 `1458410573:28` / `1458410573:777`，暗色 `1458410573:932` / `1458410573:1399`）

## 1. 实际完成改动

1. **SQLite `v13` 参与者物化索引与发件会话串联**：
   - 新增 `desktop/internal/storage/chat_participants_migration.go`（`v13`）：创建 `message_participants` 表与双索引，通过 `trg_msg_part_ai` / `trg_msg_part_au` 触发器同步展开收发邮件的 `sender_email`、`to_json`、`cc_json` 并回填存量记录。
   - 新增 `desktop/internal/outbox/queue_reply_thread.go` 并接入 `queue_ops.go`：发件入队时自动解析回复父邮件，继承同账户 `thread_id`、`in_reply_to` 与 `references_json`。
2. **正文引用与签名剥离引擎**：
   - 新增 `desktop/internal/mailproto/quote_stripper.go`（`StripQuotedMailBody`）：确定性剥离中英文引用引导行、`>` 引用行、HTML 引用容器与尾部移动签名，当剥离后为空时安全回退全文。
3. **Go `chatview` 聚合查询与 `MailService` 绑定**：
   - 新增 `desktop/internal/chatview/` 与 `desktop/services/mail_chat.go`：实现多邮箱别名自动合并（`contacts` + `contact_aliases`）、`>= 3` 人讨论自动升群与新增抄送提示、`noreply` / 退订头机器邮件自动收纳、共享附件去重聚合、待回复问题提取、多人协作建议与绑定新别名 RPC。
4. **左栏一级导航接入与旗舰四栏 UI / 官方服务商图标对齐**：
   - 在左一栏「统一收件箱」正下方新增 **`对话收件箱`** 一级导航项，并在「设置 → 常规 → 外观与界面」新增「默认邮件视图（传统列表 / 对话收件箱）」启动偏好配置。
   - 按 `Page 33` 旗舰亮暗双模设计稿全面升级四栏结构与视觉细节：新增 `chatVisualHelpers.ts` 将收发邮箱域名与账户映射至官方高清 `ProviderIcon`；左二栏升级为圆角悬浮会话卡片、VIP 金星常驻环带右下角服务商徽章、多邮箱图标叠放胶囊、`# 话题` 标签与内嵌式通知收纳匣；中栏升级带绿盾引用剥离提示的话题筛选副栏、顶部对齐来信卡片、柔和蓝边发信卡片（`#EDF3FF` / `#1B2842`）与底栏 `通过 ... 发送` 身份胶囊、双列矢量图标附件卡、带「填入草稿」按钮的 Omni AI 待拍板卡，以及独立停靠的 `Identity-Locked Reply Card`；右栏升级 `往来档案与共享库` 三列统计英雄卡、带真实 `ProviderIcon` 的已聚合邮箱列表、智能群聊建议卡与固定底栏偏好开关。全量手写文件均严格控制在 `<= 200` 行。

## 2. 验证与限制

- `task verify` 全量通过：`prettier --check`、`eslint`、`tsc --noEmit`、`vite build`、Node `162/162` 单测、Vitest `18/18` 套件 `36/36` 用例、`go vet ./...` 与 Go `27` 包全量单测全部 0 错误。
- 全仓新增与修改手写源码及样式文件逐一核验均满足 `<= 200` 行门禁。
- 相关文档：[产品范围](../../../product/PRD.md) · [架构概览](../../../architecture/OVERVIEW.md) · [测试与质量门](../../../development/TESTING.md)。

## 3. Windows 本地更新包（2026-12-01）

- 从提交 `2a1ab6e` 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.23`；前端生产压缩构建、Windows amd64 纯 Go 编译和 NSIS 安装包打包均成功。
- 主工作区最新产物：`dist/release/v0.0.2-alpha.23/OmniMail-windows-Setup-v0.0.2.alpha.23.exe`（`8,146,448` 字节 / `7.77 MB`）；复核产品版本 `v0.0.2-alpha.23`、PE 数字版本 `0.0.2.23`。
- SHA-256：`7edc6ab0e349c5fbf983a60d275c51a87971b2a8efa1c99434de06927d79ec05`；目标安装包与同目录 `SHA256SUMS.txt` 完全一致。
- 签名：沿用本机 `CN=OmniMail`（证书指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）。
- 未自动启动应用或安装程序。本地覆盖更新前建议先退出系统托盘中的旧版 OmniMail 进程。
