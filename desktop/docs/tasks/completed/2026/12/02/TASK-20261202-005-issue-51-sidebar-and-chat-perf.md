# TASK-20261202-005: 优化深色模式写信按钮、侧栏账户折叠与标签计数，并治理对话视图内存与读盘性能

- **状态**：Completed（代码已完成，两阶段均通过 Claude Opus 独立审查与全量 `task verify` 验证）
- **实现提交**：`2f001dcd62ea8a0f06835b38622b0a2a2695ea32`（`feat(mail): 优化侧栏深色写信与账户折叠并治理对话视图读盘内存 (#51)`）
- **关联 Issue**：[#51](https://github.com/mibgb65-cloud/OmniMail-APP/issues/51)
- **协同研发角色**：
  - **主 Agent（Tech Lead）**：Gemini 4 Carbon High（方案制定、接口契约、工作树编排、联调验收）
  - **后端开发 Agent**：Codex（Go 服务、SQLite v15/v16 迁移与窄覆盖索引、分页/批量查询、磁盘基准实测）
  - **前端开发 Agent**：Gemini 4 Neon（深色令牌与焦点环、侧栏折叠记忆、窄窗待发入口、对话分页与按需 HTML、Vitest 单测）
  - **独立高级审查 Agent**：Claude Opus（阶段二架构预审、阶段一/二多轮独立代码审查与验收签收）
- **关联文档**：[`docs/product/PRD.md`](../../../../../product/PRD.md) · [`docs/architecture/OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`docs/plans/CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 原始需求与根因汇总

1. **深色模式「写邮件」按钮过亮与焦点环裁切**：深色模式下 `--brand-primary: #f1f5f9` 使侧栏通栏按钮呈高亮白块，且 `.sidebar-core-fixed` 的 `overflow: hidden` 裁切了外扩键盘焦点环。
2. **多账户（30+）侧栏无法折叠**：`SidebarAccountSection` 标题不可收起，账户多时需长距离滚动才能触达下方标签。
3. **窄窗口（`<= 1024px`）导航抽屉缺失「待发送队列」「定时邮件」**：宽侧栏单独内联渲染待发/定时入口，窄抽屉 `LeftNavDrawer` 遗漏。
4. **侧栏标签数量随翻页跳变**：前端 `countLabelUsage(mails)` 仅统计当前已加载分页切片（每页 50 封）。
5. **30 账户与对话视图内存、CPU 及读盘偏高**：`chatview` 列表查询读取最多 1,500 封完整正文/HTML/原始头穿透 SQLite 溢出页；会话详情无分页加载全部气泡并逐条 `N+1` 查附件；前端 `useChatViewData` 将依赖 `[accounts, contacts, mails]` 的 `demoFallback` 放入 `reloadList/reloadDetail` 依赖，导致后台 30 账户状态跳变时反复重查；对话模式下普通列表仍在后台重拉；零增量同步轮询仍汇总计数广播空 `MailDelta`。

## 2. 实际改动摘要

1. **阶段一 · 侧栏与深色模式体验优化（第 1～4 项）**：
   - 新增 `--compose-cta-*` 专用主题令牌（深色 `#1d4ed8` / 悬停 `#2563eb` / `#f8fafc` 前景），覆盖宽侧栏、窄抽屉、窄轨图标与通讯录主按钮，移除 `.sidebar-core-fixed` 对焦点环的裁切并补齐 `:focus-visible` 样式；
   - 新增 `SidebarAccountSectionHeader.tsx` 与 `useSidebarAccountsCollapse.ts`，实现左右独立双按钮（`aria-expanded`、`aria-controls`、异常圆点 `role="img"`）、单账户筛选复位胶囊、折叠自动清理悬空浮层、零账户保护及按空间键 `omnimail.sidebar.accountsCollapsed.v1.<profileId>` 跨重启与双实例实时同步；
   - 抽离 `SidebarPendingSection.tsx` 挂载至 `SidebarAccountsAndLabels.tsx` 顶部，宽侧栏与 `LeftNavDrawer` 共用显示与 `!searchQuery` 高亮条件；
   - SQLite v15 新增 `idx_msg_labels_label(label_id, message_id)` 反向覆盖索引，拆出 `search.GetScopedCounts`（`CROSS JOIN` 固定由标签索引驱动、异常容错降级且不增加后台 `MailDelta` 负担），前端 `useMailScopedCounts` + `useMailLabels` 实现三态乐观增减、`countSeq` 乱序保护与 `finally` 对账。
2. **阶段二 · 对话视图轻量化与 30 账户磁盘、内存治理（第 5 项）**：
   - 新建零循环依赖叶子包 `internal/mailsignal`；SQLite v16 新增 `message_chat_digest(...) WITHOUT ROWID` 窄边表 + 正文变更失效触发器 `trg_msg_digest_au`、`idx_msg_chat_recent` / `idx_msg_counts_cover` / `idx_msg_mb_recent` 三条覆盖索引及 `chat_peer_overrides` 表，修复 v13 `trg_msg_part_au` 抄送触发器 `NEW.cc_json`；
   - 入库/发件写入同步维护摘要，后台低优协程按键集游标与 `8 MiB` 字节预算单趟回填存量摘要（含 `SQLITE_BUSY` 退避重试）；
   - `ListConversations` 先由 `idx_msg_chat_recent` 反向扫描取前 1,500 条窄候选，再仅批读 `messages` 正文之前的头部列与摘要边表（零溢出页穿透）；`CollectUnreadMailIDs` 覆盖归档未读副本并排除非线程会话中的群聊邮件；
   - `GetConversationDetail` 与新增 `GetChatConversationPage` 在全会话窄行完成去重、累计 `ccAdded`、全会话 `AllMessageIDs` 与会话级元数据聚合后，仅按页批量读取正文、附件与发件队列状态（直聊/群聊首屏 50 条、通知订阅 20 条、历史页默认 30 条，首屏仅最新最多 5 条富排版气泡内联 HTML，其余由 `GetChatBubbleHTML` 单封按需拉取）；
   - 前端 `useChatViewData` 剥离桌面端对 `accounts / contacts / mails` 的无效重查依赖，接入 800ms 节流有效 `MailDelta` 并基于 `allMessageIds` 增量剔除已删/撤回历史气泡；`useChatStreamScroll` 保持向上翻页滚动锚点零跳动；`useChatBubbleHtmlCache` 按 `${profileId}:${blockRemoteImages}` 即时失效缓存并实施活跃会话保护的 150 条有界淘汰与单作用域单次自动拉取守卫；修复系统通知跳转与「查看原邮件」跨文件夹锚定；对话模式下挂起普通列表 `ListMessages` 后台重拉；`SyncWorker` 抑制零实际变更空轮询的 `MailDelta` 广播。

## 3. 10,000 封长 HTML 磁盘库基准对比实测

环境：Windows amd64、Go 1.26.2、Intel i7-14650HX；30 个账户、10,000 封磁盘 SQLite 邮件（最新 1,500 封含 `64 KiB` HTML，含 SQL 驱动计数包装器）：

| 路径 | 耗时 (`ms/op`) | 堆分配 (`MiB/op`) | 分配次数 (`allocs/op`) | SQL 次数 (`SQL/op`) |
| --- | ---: | ---: | ---: | ---: |
| 对话列表 · 旧全字段扫描 | `2,024.52` | `157.46` | `184,284` | `4` |
| **对话列表 · 新（摘要齐全）** | **`10.35`** | **`5.66`** | **`79,192`** | `5` |
| 对话列表 · 新（首开摘要表为空兜底） | `1,496.28` | `47.31` | `144,030` | `7` |
| 对话详情 · 旧（主键点查 + 1,500 条完整气泡） | `2,295.46` | `443.01` | `281,234` | `1,507` |
| **对话详情 · 新（首屏 50 条）** | **`77.86`** | **`22.74`** | **`259,616`** | **`9`** |
| 对话详情 · 新（历史翻页 30 条） | `61.44` | `17.70` | `205,759` | `6` |
| 单封按需 HTML · 新（`GetChatBubbleHTML`） | `0.18` | `0.13` | `50` | `1` |
| 收集会话未读 ID · 新（`CollectUnreadMailIDs`） | `32.54` | `6.95` | `100,430` | `4` |
| 文件夹计数 · 旧（`GetFolderCounts`） | `3.47` | `0.0025` | `74` | `3` |
| **文件夹计数 · 新（单条覆盖索引扫描）** | **`1.20`** | `0.0087` | `615` | **`2`** |

## 4. 实际验证与未验证事项

- **已执行验证（全部通过）**：
  - `task verify` 全量退出码 `0`：Wails v3 强类型绑定生成（13 Services、183 Methods、138 Models）、`gofmt`、Prettier、ESLint（`0 errors`）、`tsc --noEmit` + Vite 构建、**170 项 Node 测试**、**30 个测试文件 / 61 项 Vitest 测试**、`go vet ./...`、**全量 28 个 Go 包单元测试**（含新增 `mailsignal`、v15/v16 迁移、`EXPLAIN QUERY PLAN` 覆盖索引与点查断言、分页/回填/空轮询抑制单测）及 `bin/omnimail.exe` 构建；
  - macOS Apple Silicon 纯 Go 交叉编译通过：`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go vet -tags purego ./...` 与 `go build -tags purego` 均退出 `0`；
  - 单文件行数核查：工作树内全部 **137 个手写前后端源码与测试文件物理行数均 `<= 200` 行**；
  - 主工作区核查：主目录 `E:\go\new\wails3-v\newui\OmniMail-APP` 未受任何污染。
- **未验证事项**：
  - 未启动桌面 GUI 进程，未在 macOS 真机 30 个在线第三方邮箱长跑 10 小时环境下复采系统 `footprint` 与磁盘 I/O。
