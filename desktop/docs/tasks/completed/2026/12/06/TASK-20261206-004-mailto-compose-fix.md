# 修复 macOS Safari `mailto:` 唤起未打开写信窗及跨端预填链路优化（#77）

- 状态：Completed（实现提交 `b72c14f`，已通过全量门禁与 macOS 双架构纯 Go 编译校验）
- 原始需求：修复 [#77](https://github.com/mibgb65-cloud/OmniMail-APP/issues/77) —— macOS 下从 Safari 点击官网「给我们写信」（`mailto:` 链接）仅唤起 OmniMail 主窗口、未打开新邮件撰写页且未生成草稿；一并收口排查发现的写信预填异步竞态丢主题/正文、热唤起双事件重复创建草稿、RFC 6068 `mailto:` 解析兼容性，以及 PIN 锁屏 / 0 邮箱账户 / 编辑中草稿防丢字边界。
- 范围：
  - **桌面端原生唤起与打包声明**：[platform_darwin.go](../../../../../../platform_darwin.go)、[launch_intent.go](../../../../../../launch_intent.go)、[tray_and_instance.go](../../../../../../tray_and_instance.go)、[Info.plist.tmpl](../../../../../../build/darwin/Info.plist.tmpl)、[launch_intent_test.go](../../../../../../launch_intent_test.go)。
  - **后端草稿原子预填**：[types.go](../../../../../../internal/outbox/types.go)、[drafts.go](../../../../../../internal/outbox/drafts.go)、[draft_prefill_test.go](../../../../../../internal/outbox/draft_prefill_test.go)。
  - **前端 `mailto:` 解析、原子写信与桌面状态守卫**：[mailtoParser.ts](../../../../../../frontend/src/state/mailtoParser.ts)、[storageHelpers.ts](../../../../../../frontend/src/state/storageHelpers.ts)、[composeApi.ts](../../../../../../frontend/src/services/composeApi.ts)、[composeDraftHelpers.ts](../../../../../../frontend/src/state/composeDraftHelpers.ts)、[useComposeStore.ts](../../../../../../frontend/src/state/useComposeStore.ts)、[useMailtoIntentQueue.ts](../../../../../../frontend/src/state/useMailtoIntentQueue.ts)、[desktopActions.ts](../../../../../../frontend/src/state/desktopActions.ts)、[desktopBridgeTypes.ts](../../../../../../frontend/src/state/desktopBridgeTypes.ts)、[useDesktopBootstrap.ts](../../../../../../frontend/src/state/useDesktopBootstrap.ts)、[useDesktopBridge.ts](../../../../../../frontend/src/state/useDesktopBridge.ts)、[useReaderLinkHandlers.ts](../../../../../../frontend/src/components/mail/reader/useReaderLinkHandlers.ts)、[AppContext.tsx](../../../../../../frontend/src/state/AppContext.tsx)、[toastsAndErrors.ts](../../../../../../frontend/src/i18n/zh/toastsAndErrors.ts)、[toastsAndErrors.ts (en)](../../../../../../frontend/src/i18n/en/toastsAndErrors.ts)。
  - **测试与文档更新**：[mailto-launch.test.mjs](../../../../../../frontend/tests/mailto-launch.test.mjs)、[mailto-compose-intent.spec.tsx](../../../../../../frontend/spec/mailto-compose-intent.spec.tsx)、[CURRENT.md](../../../../../plans/CURRENT.md)、[OVERVIEW.md](../../../../../architecture/OVERVIEW.md)。

## 实际改动

1. **macOS Apple Event 原生协议桥接与打包声明**：
   - 在 `platform_darwin.go` 接入 `events.Common.ApplicationLaunchedWithUrl`（`kAEGetURL`）与 `events.Common.ApplicationOpenedWithFile`，经 `DesktopService.handleExternalOpenArg` 统一执行可信边界校验、`app.Show()` 解除隐藏、唤醒主窗口与冷热启动意图转发；
   - 在 `launch_intent.go` 将 `mailto:` 安全上限从 `1024` 放宽至 `8192` 字节并拦截控制字符；在 `Info.plist.tmpl` 补齐 `LSHandlerRank` 与 `omnimail` URL Scheme 声明。
2. **单通道事件收敛与一次性原子创建预填草稿**：
   - 移除 `tray_and_instance.go` 与 `desktopActions.ts` 中重复广播/订阅的 `app:open-mailto` 和 `app:open-file`，统一收敛至 `omnimail:desktop:intent`，消除单次热唤起创建两封重复草稿的缺陷；
   - `outbox.CreateDraftRequest` 新增 `PrefillCc` / `PrefillBcc`（有值自动展开 `ShowCcBcc`），前端 `openPrefilledCompose` 一次性原子传递 `to`/`cc`/`bcc`/`subject`/`body` 给后端，修复桌面端异步 `CreateDraft` 覆盖丢失主题与正文的竞态（含邮件阅读器内点击 `mailto:`）。
3. **RFC 6068 解析加固与桌面状态守卫**：
   - 新增 `mailtoParser.ts`，保留百分号编码下的字面量 `+`、容错孤立 `%`、按首个 `?` 切分并剥离 `#fragment`、合并路径与 `?to=` 多收件人、兼容大小写无关的 `cc`/`bcc`/`subject`/`body`；
   - 在切换至新草稿前自动落库未满 `2s` 防抖窗口的在编草稿并弹出轻提示；新增 `useMailtoIntentQueue.ts` 在 PIN 锁屏期间挂起意图并在解锁后自动弹出写信窗，在 0 邮箱账户时给出中文提示并引导接入邮箱，且不强行重置日历/通讯录等当前工作区视图。

## 验证结果

- `task verify`：Wails 绑定、`gofmt`、Prettier、ESLint（0 error）、Node 测试（178 项）、Vitest 全量测试套件（42 文件 83 项断言）、`go vet` 与 `go test ./...` 全部通过，所有手写文件均 `<= 200` 行。
- `CGO_ENABLED=0 GOOS=darwin GOARCH={arm64,amd64} go vet/build -tags "production,purego" ./...`：macOS 双架构纯 Go 静态检查与编译全部通过。
- 未验证事项：macOS 实机 Safari 点击 `https://apps.suyoua.com/#contact` 唤起 `.app` Bundle 的视觉交互待 macOS 实机验收。
- 关联文档：[当前状态](../../../../../plans/CURRENT.md) · [架构概览](../../../../../architecture/OVERVIEW.md)。
