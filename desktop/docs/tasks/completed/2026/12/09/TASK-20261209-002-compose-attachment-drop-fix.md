# TASK-20261209-002 修复写信弹窗附件拖拽、粘贴与持久化无法加载的问题 (#120)

- **状态**：Completed
- **创建日期**：2026-12-09
- **完成日期**：2026-12-09
- **关联 Issue**：`#120`（【bug】附件无法加载到邮件上面）

## 问题与根因

1. **主窗口未开启 Wails 文件拖放且缺少 `data-file-drop-target` 标记**：
   - `desktop/window_state.go` 的 `mainWindowOptionsForOS` 未开启 `EnableFileDrop: true`；同时写信弹窗 `.compose-modal-card` 与对话回复胶囊 `.chat-composer-capsule` 未标注 `data-file-drop-target`。
   - `@wailsio/runtime` 在 `document.documentElement` 的冒泡阶段监听 `dragenter` / `dragover`（晚于 React `#root` 冒泡回调），当 `enableFileDrop === false` 或目标无 `[data-file-drop-target]` 祖先时会强制覆写 `event.dataTransfer.dropEffect = 'none'`，导致写信窗虽然显示蓝色「松开鼠标，立即添加到邮件附件」浮层，但鼠标呈红色禁止图标（`🚫`）且松手后系统直接取消投递；在 macOS / Linux 下原生拖拽层亦被禁用或拦截。
2. **Windows 开启 `WebView2CompositionHosting = true` 后宿主 `HWND` 未注册 OLE `IDropTarget`**：
   - `#107` 启用 DirectComposition 合成托管后，WebView2 不再创建子 `HWND`，而 Wails v3 `v3.1.0` 未在宿主 `HWND` 上执行 `OleInitialize` + `RegisterDragDrop`，且跨平台原生文件拖放统一走 `WindowFilesDropped` 而非 DOM `DataTransfer.files`。
3. **写信编辑器 `Ctrl+V` 粘贴普通文件未接入附件栏 & 异步合并附件存在闭包陈旧覆盖**：
   - TipTap `handlePaste` 仅提取 `image/*` 粘贴为内嵌图，复制本地非图片文件（如 PDF / MP4 / ZIP）在正文 `Ctrl+V` 时被忽略；`useComposePickers` 与 `useComposeDropZone` 在异步 `await` 后基于旧闭包 `draft.attachments` 拼接，并发添加时易丢失附件。
4. **草稿 CAS 附件孤儿回收遗漏 `drafts.attachments_json` & 空字节附件校验过严**：
   - `BlobStore.CleanOrphanBlobs` 未扫描 `drafts.attachments_json` 中落盘在 `AttachmentsDir()` 下的附件哈希（含 `attachments/xx/<sha256>` 二级分片目录），清理缓存后会导致草稿附件文件丢失；`SaveDraftAttachmentBytes` 拒绝 0 字节附件。

## 实际改动

1. **桌面窗口文件拖放与 Windows OLE `IDropTarget` 桥接**：
   - `desktop/window_state.go`、`desktop/window_chrome_test.go`：主窗口启用 `EnableFileDrop: true` 并补充三平台单测断言。
   - `desktop/internal/events/file_drop.go`、`desktop/file_drop_runtime.go`、`desktop/main.go`：监听 `events.Common.WindowFilesDropped` 校验去重本地文件并广播 `omnimail:desktop:files-dropped`。
   - `desktop/file_drop_hdrop_windows.go`、`desktop/file_drop_windows.go`、`desktop/file_drop_register_windows.go`、`desktop/platform_windows.go`：为 Windows DirectComposition 宿主 `HWND` 注册纯 Go COM `IDropTarget`，支持 High-DPI 逻辑像素换算、`MK_SHIFT` 修饰键追踪与 `CF_HDROP` Unicode 路径提取。
2. **前端写信与对话胶囊拖放、粘贴与函数式附件追加**：
   - `desktop/frontend/src/state/composeDraftHelpers.ts`、`useComposeStore.ts`、`useComposePickers.ts`：新增 `appendDraftAttachments` 函数式合并（校验 `targetDraftId` 并即时同步 `draftRef`），修复多次/异步添加附件的陈旧闭包覆盖。
   - `desktop/frontend/src/services/fileDropEvents.ts`、`useNativeFileDropSurface.ts`、`composeDropUpload.ts`、`useComposeDropZone.ts`、`ComposeModal.tsx`、`ChatComposerCapsule.tsx`、`useChatCapsuleMedia.ts`、`composeMediaApi.ts`：标注 `data-file-drop-target="compose" | "chat-capsule"`，接入 `.file-drop-target-active` 悬停浮层与 `omnimail:desktop:files-dropped`（按住 `Shift` 拖入图片直读本地路径内嵌正文，普通附件直绑本地路径免 Base64 膨胀）。
   - `desktop/frontend/src/components/compose/editor/composeExtensions.ts`、`composeEditorTypes.ts`、`useComposeTipTap.ts`、`ComposeRichEditor.tsx`、`ComposeInsertGroup.tsx`：支持 `Ctrl+V` 粘贴非图片文件自动添加至邮件附件，并为工具栏回形针按钮补齐 `aiBusy` 禁用与 `onMouseDown` 防失焦。
3. **草稿 CAS 附件保护与回归测试**：
   - `desktop/internal/storage/cas_gc.go`、`cas_zstd_test.go`：`CleanOrphanBlobs` 使用 `filepath.Rel` 识别并保留 `drafts.attachments_json` 引用的分片 CAS 附件。
   - `desktop/internal/outbox/inline_images.go`、`inline_images_test.go`：`SaveDraftAttachmentBytes` 兼容 0 字节文件并补齐清理后发信闭环测试。
   - `desktop/file_drop_test.go`、`desktop/file_drop_windows_test.go`、`desktop/frontend/spec/issue120-compose-attachment.spec.tsx`：覆盖 Win32 COM `IDropTarget` + Unicode `CF_HDROP`、原生拖放事件、`Shift` 内嵌图、剪贴板粘贴分流与并发追加。

## 验证结果

- 所有新增与修改手写源码文件均严格控制在 `<= 200` 行。
- `wails3 generate bindings`、`gofmt -l .`、`pnpm format:check`、`pnpm lint`、`pnpm typecheck`、`pnpm build:dev`：全部通过。
- 前端测试（`pnpm test`）：Node 单元测试 `188/188` 通过，Vitest 组件测试 `59/59` 文件（`110/110` 用例）通过。
- Go 静态检查、测试与构建：`CGO_ENABLED=0 go vet ./...`、`go test ./...`（全部 28 个测试包全绿）、`go build`、`GOOS=darwin GOARCH=arm64 go vet -tags="production,purego" ./...`、`GOOS=linux GOARCH=amd64 go vet -tags="purego,gtk3" ./...` 全部通过。
