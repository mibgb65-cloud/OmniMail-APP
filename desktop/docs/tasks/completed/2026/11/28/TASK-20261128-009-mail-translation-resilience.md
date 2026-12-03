# TASK-20261128-009：邮件翻译链路稳定性与长邮件体验升级（P0 看门狗/拆批兜底 → P1 超长切分/毒丸隔离 → P2 有界并发/重试失败项）

- **状态**：`Completed`
- **日期**：`2026-11-28`

## 1. 目标与范围

1. **P0（活跃进展看门狗 + 宽容解析 + 二分拆批与单条纯文本兜底）**：
   - 移除 `TranslateMail` 硬编码 `120s` 整封超时，改为单请求超时（`TranslationTimeoutSec`）+ 无进展活跃看门狗（`max(90s, 3*singleTimeout)`，每次批次/单条/子块成功落盘即重置）+ 动态安全上限 `clamp(pendingBatches*25s, 5m, 15m)`；
   - `readIndexedTranslations` 宽容提取最外层 `{...}` JSON 对象并兼容数值键空白与 Markdown 代码围栏，免费引擎对偶发格式/截断错误短暂重试 1 次，并打标可降级错误（`flagSplittable`）；
   - 实现递归二分拆批降级（`len > 1` 二分拆为左右两半，递归至 `len == 1` 时切换为不要求 JSON 的纯文本直翻通道 `translateSingle`）。
2. **P1（超长噪声过滤 + 透明子切分拼接 + 单条毒丸隔离跳过与连续失败熔断）**：
   - `canTranslateText` 过滤长度 `> 120` 且无空白、无中日韩字符的无意义长串（追踪参数、哈希、Base64）；
   - 新增 `translation_split.go`：取消单段 `> 4800` 硬拒，单封总上限提升至 `100000` 字 / `800` 段；对超安全阈值（免费引擎 `700` 字 / AI 模型 `1500` 字）或触发 `finish_reason == "length"` / 单条超时的长段，按「换行与句末标点 → 子句标点与单词空格 → rune 硬切」三级切分，逐块纯文本翻译后按原分隔符原位拼回 `Segments[orig]`；
   - 区分全局致命错误与单条毒丸失败：单条失败保留原文并计数 `FailedSegments`（幂等扩展 SQLite `mail_translations.failed_segments` 列与前端 `readBatch` 边界），连续失败满 `3` 次触发熔断停止并保存已有进度。
3. **P2（有界小并发调度 + 顶栏「重试失败项」体验升级）**：
   - 升级为首批发热探测 + 有界并发 worker 池（免费引擎默认并发 `2`，遇 HTTP `429` 或限流业务码自动降为 `1` 并退避重试；BYOK AI 默认并发 `3`），通过有序提交缓冲区互斥合并 `r.Segments`、写入 SQLite 检查点并推送增量事件；
   - 前端顶栏在遍历到底且仅剩跳过失败项时展示 `已译 X / Y 条 · Z 条保留原文（原因）` 及 `重试失败项` 按钮，中途中断则保持 `从第 N 条继续`。

## 2. 涉及主要文件

- **后端**：`desktop/internal/ai/mail_translation.go`、`translation_watchdog.go`、`translation_errors.go`、`translation_parse.go`、`translation_engine.go`、`translation_bilibili.go`、`translation_byok.go`、`providers.go`、`translation_retry.go`、`translation_segments.go`、`translation_split.go`、`translation_worker.go`、`translation_run.go`、`translation_cache.go`、`desktop/internal/events/mail_translation.go`、`desktop/internal/storage/translation_cache_migration.go`
- **前端**：`desktop/frontend/src/components/mail/translation/translationProgress.ts`、`translationStreamState.ts`、`TranslationContext.tsx`、`bannerProgress.ts`、`TranslationBanner.tsx`、`TranslationBannerView.tsx`、`desktop/frontend/src/i18n/zh/translationAndAi.ts`、`desktop/frontend/src/i18n/en/translationAndAi.ts`
- **测试**：`desktop/internal/ai/translation_resilience_test.go`、`translation_concurrency_test.go`、`mail_translation_test.go`、`mail_translation_progress_test.go`、`desktop/frontend/tests/translation-banner-progress.test.mjs`、`mail-translation-progress.test.mjs`

## 3. 验证结果

- 全部手写修改与新增源码/测试文件均控制在 `<= 200` 行以内；
- `task bindings`、`task verify`（含 `gofmt`、`prettier --check`、`eslint`、`tsc --noEmit`、前端 153 项 Node 单测 + 11 项 Vitest 单测、`go vet ./...`、`go test ./...`）及 `pnpm --dir desktop/frontend build` 全部通过；
- 已基于提交 `0a6216a` 完成本地 Alpha 安装包构建：`dist/release/v0.0.2-alpha.11/OmniMail-windows-Setup-v0.0.2.alpha.11.exe`（`PE=0.0.2.11`，含 Authenticode 签名与 `SHA256SUMS.txt`）。
