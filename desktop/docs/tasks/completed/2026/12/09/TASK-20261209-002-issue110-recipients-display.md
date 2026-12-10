# TASK-20261209-002 修复邮件收件人过多时只显示省略号且无法展开查看（#110）

- **状态**：Completed
- **创建日期**：2026-12-09
- **完成日期**：2026-12-09
- **关联议题**：GitHub Issue #110（`邮件收件人过多时无法正常显示`）

## 原始需求与范围

- 用户反馈：邮件收件人过多时无法正常显示，后面只会显示缩略号（`...`）。
- 范围（桌面端 `desktop/`）：
  1. 确保后端解析、入库与列表/详情 DTO 序列化完整保留全部 `To`、`Cc`、`Bcc` 收件人，不静默截断，并为含逗号/分号的显示名补齐引号保护。
  2. 升级邮件阅读器会话头部（`ReaderThreadCard` 全会话展开卡片）及智能体邮箱阅读器（`WorkBuddyThreadCard`、`MuseMessageCard`）收件人展示，提供紧凑的 `+N 人 · 展开` / `详情` ⇄ `收起` 交互与 `FadeScroll` 限高滚动列表，完整呈现每位收件人姓名与邮箱地址。
  3. 加固写信窗收件人芯片容器（`RecipientInputRow` / `compose.css`）的限高纵向滚动、超长单枚芯片防挤压与多地址批量粘贴自动拆分。

## 根因与实际改动

1. **后端无损序列化与 `Bcc` 补齐**：
   - `desktop/internal/mailproto/{header_bcc.go,mime_parser.go}`、`desktop/internal/syncer/{store_ingest.go,worker_jmap_ingest.go}`、`desktop/internal/mailimport/{prepare.go,writer.go}`、`desktop/internal/outbox/drafts_mirror.go`：补齐 `Bcc` 解析、JMAP/导入/草稿镜像入库与地址结构化保留。
   - `desktop/internal/search/{dto.go,detail.go,detail_dedup.go,list_batch.go,labels.go,query.go}`：在 `MailItemDTO` 与 `ThreadMessageDTO` 透传 `Bcc`，`to:` 检索同步覆盖 `bcc_json`，并在 `formatAddrJSON` 中对含 `,;"<>` 的显示名执行标准引号包裹，防止多收件人分隔歧义。
2. **阅读器多收件人展开/收起与限高滚动**：
   - 新增 `desktop/frontend/src/utils/recipientList.ts`：无损解析海量收件人字符串与数组，兼容引号逗号显示名与历史无引号逗号显示名，并修复 `composeDraftHelpers.ts` 全部回复对含逗号显示名的误切分。
   - 新增 `desktop/frontend/src/components/mail/reader/{ReaderRecipientSection.tsx,ReaderDetailHeaders.tsx}`、`desktop/frontend/src/styles/mail-reader-recipients.css` 与中英双语词条 `desktop/frontend/src/i18n/{zh,en}/readerRecipients.ts`：
     - 首屏保持单行紧凑摘要，多收件人自动显示 `+N 人 · 展开`（英文 `+N more`）胶囊，单收件人保留 `详情`（`Details`），折叠会话卡显示 `+N 人` 计数徽标；
     - 展开后按 `发件人 / 收件人 / 抄送 / 密送 / 安全验证` 分栏并附人数角标，每位收件人以姓名 + `<email>` 完整换行展示（彻底移除单行 `.truncate` 省略截断），外层接入 `FadeScroll`（`max-height: 220px`）保障数百位收件人场景下头部排版稳定；
     - 同步接入 `ReaderThreadCard.tsx`（含非末封已展开会话消息）、`WorkBuddyThreadCard.tsx` 与 `MuseMessageCard.tsx`。
3. **写信收件人芯片容器防溢出与粘贴拆分**：
   - `desktop/frontend/src/components/compose/RecipientInputRow.tsx` 与 `desktop/frontend/src/styles/compose.css`：为 `.recipient-chips` 增加 `max-height: 96px; overflow-y: auto` 与新增自动滚底、`.recipient-chip-text` 内部单枚长地址防挤出删除按钮，以及批量粘贴逗号/分号/换行分隔地址自动拆分为多枚芯片。

## 验证结果

- `wails3 generate bindings`：通过
- `gofmt -l .` & `prettier --check .`：通过
- `pnpm --dir frontend lint` & `pnpm --dir frontend typecheck`：通过（0 错误）
- `pnpm --dir frontend test`：`node --test` 191/191 通过，Vitest 59 文件 111/111 用例通过（含新增 `tests/reader-recipients.test.mjs` 与 `spec/reader-recipients-display.spec.tsx`）
- `pnpm --dir frontend build:dev`：通过
- `go vet ./...`、`go test ./...`（含新增 `internal/search/recipients_display_test.go`）与 `go build`：全部通过
- 未验证事项：无
