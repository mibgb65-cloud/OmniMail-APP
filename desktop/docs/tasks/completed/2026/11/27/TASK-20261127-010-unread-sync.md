# 全部已读与同步通知闭环

- 状态：Completed
- 日期：2026-11-27
- 实现提交：`57bbdc6`（分支 `feat/sensitive-mail-tiered-guard`）
- 本地打包：`v0.0.2-alpha.2`（`dist/release/v0.0.2-alpha.2/OmniMail-windows-Setup-v0.0.2.alpha.2.exe`，未发布线上 Release）
- 范围：同步来源与最终未读门控、Windows 通知 1.8s 突发聚合/按范围清除、作用域全部已读与 6s 撤销、IMAP 连续 UID 区间写回与全量未读标志对账、双主题四入口（顶栏/文件夹右键/账号右键/快捷键与命令面板）及自动化测试。
- 原行为：首次接入与历史回填未静默且已读入库仍弹系统通知；Windows 通知逐条串行拉起子进程且不可清理；缺少作用域全部已读与撤销闭环；`FlushOpQueue` 逐 UID 写回且 `syncExistingFlags` 硬截断 120 封。
- 方案：复用现有工作空间、SQLite 事务（启用 `_txlock=immediate` 消除并发读写锁升级冲突）、同步队列和 `ToastStack`；以实际变更的邮件 ID 精确撤销并互抵待冲刷 `imap_op_queue` 记录。翻译缓存迁移已占用 v5，未读作用域与队列索引使用 v6。
- 设计参考：本地 `OmniMail-redesign.fig` 第 15 页，亮色 `1758203748:7`、暗色 `1758203748:291`。
- 验证计划：入库门控与托盘/通知清理联动单测、滑动窗口突发聚合与防饥饿单测、SQLite v6 幂等迁移与模拟 IMAP 区间合并/全量对账单测、Vitest 四入口交互测试，以及用户指定验收命令与 `task verify`。

## 实施与验证

- `IngestMessage` 与 `MailPipelineCoordinator.AfterMessageCommit` 引入 `IngestSource`（`initial` / `backfill` / `incremental`）与 `finalUnread` 严格门控：首次同步、`UIDValidity` 重建与历史回填一律不触发自动回复与系统通知；网页端已读或规则标已读邮件入库零弹窗。
- `SystemToastQueue` 实现首次空闲入队定长 1.8s 突发聚合（防持续到达饥饿）、最近 500 条 `MailID` 去重、多邮箱短签折叠（超过 3 个显示「等 N 个邮箱」）及按账号或全局 `ClearPending`；切换空间或执行对应范围全部已读时即时清理待弹通知并刷新系统托盘未读数。
- 新增 SQLite v6 局部索引 `idx_msg_unread_scope` 与队列索引 `idx_imap_op_acc_msg`；`MarkAllReadLocalAndQueue` 支持账号、文件夹、标签与检索视图作用域过滤及 `SmallOnly` 事务内 50 封复核，`enqueueMessageOps` 支持未冲刷已读/未读与星标指令互抵；`FlushOpQueue` 按邮箱合并单次 `SELECT` 与 200 UID 连续区间 `STORE`/`MOVE`/`UID EXPUNGE`，`syncExistingFlags` 合并最近 120 封与全量本地未读并避让待写回队列。
- 前端补齐 `CheckCheckIcon`（`24×24`、`strokeWidth=1.8`）、列表顶栏按钮、侧栏/抽屉文件夹右键、账号右键、`Ctrl+Shift+A` 与命令面板入口；`1~50` 封直达并弹出 6s 倒计时撤销胶囊，`>50` 封经主色确认弹窗防误触；已读圆点与字重 150ms 平滑退场且收起占位，支持 `prefers-reduced-motion: reduce` 降级。
- `desktop` 下 `go test ./...`（含 15 轮并发压测）、`frontend` 下 `npm run typecheck`、`npm test`（139 项 Node 单测 + 4 项 Vitest DOM 交互测试）、`npm run build` 及根目录 `task verify` 全部零报错通过；所有变更与新增手写源码及测试文件均不超过 200 行。
- 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.2` 成功构建带 `CN=OmniMail` Authenticode 签名的本地更新安装包 `dist/release/v0.0.2-alpha.2/OmniMail-windows-Setup-v0.0.2.alpha.2.exe`（7.43 MB，SHA-256：`df1e7f3618cac9cf1e1abe8d3462f41a987cec41b4e82f14c6bd6ba10b500c6a`）及 `SHA256SUMS.txt`。
- 已对照本地设计稿节点核验结构、文案与亮暗 Token，未自动启动桌面窗口做真机视觉走查，待本地安装 `v0.0.2-alpha.2` 实测。
- 关联：[产品范围](../../../../../product/PRD.md)、[架构](../../../../../architecture/OVERVIEW.md)、[编码规范](../../../../../development/CODING_RULES.md)、[测试说明](../../../../../development/TESTING.md)、[当前状态](../../../../../plans/CURRENT.md)。
