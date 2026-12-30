# TASK-20261229-008 · 智能体图片上传预览、拖拽与灯箱

## 原始需求

上传图片有预览、独立的上传图片按钮，支持图片直接拖到对话框，对话框显示图片预览，点击可全屏灯箱预览。

## 范围

- 智能体输入框增加独立图片上传按钮（原生文件对话框仅筛选图片），保留原有混合文件上传按钮。
- 上传图片在输入框上方显示缩略图预览和移除按钮；点击缩略图打开全屏灯箱，支持多图切换。
- 输入框区域支持拖入本地图片/文件，桌面端走现有 Wails 原生落盘桥接暂存；浏览器预览模式无本机路径，不额外提供上传接口。
- 新增只读图片流路由 `/omnimail-upload/<id>`，校验当前工作空间、上传记录与文件版本，供缩略图和灯箱加载。
- 补充前端与 Go 测试，更新文档并归档任务；不涉及 Android / iOS，不创建 Git 提交，不启动应用。

## 实现计划

1. `AgentService` 增加图片专用选择方法，复用既有上传入库校验；Wails 绑定同步生成。
2. 主进程资源处理器增加上传图片流，按 `omni_uploads` 记录和版本哈希读取，TIFF 渲染为浏览器可显示格式。
3. 前端上传 hook 增加 `pickImages` 与落盘路径暂存；增加上传图片缩略图组件、图片按钮与灯箱打开逻辑。
4. 智能体输入框接入 `agent-composer` 拖放目标，显示拖入高亮；图片缩略图带无障碍标签与移除操作。
5. 跑 Go 与前端验证并归档任务记录。

## 完成情况

- 后端新增 `AgentService.PickOmniImages`（仅筛选常见图片格式）并生成 Wails 绑定；新增 `desktop/upload_stream.go`，通过 `/omnimail-upload/<id>` 核对活跃工作空间、32 位十六进制 ID、`omni_uploads` 图片 MIME、大小和 SHA-256 版本哈希；TIFF 经 `agentupload.ReadImage` 转为 PNG/JPEG，响应带 `nosniff`、CSP、私有缓存和 ETag。
- 前端上传 hook 增加 `pickImages`，输入框新增独立图片按钮（`AgentUploadButtons`），已选图片在引用栏上方显示缩略图，支持移除及点击调用全局图片灯箱按同批图片切换。
- 输入框接入 `agent-composer` 拖放目标：Wails 原生拖拽事件按路径暂存上传，拖拽悬停显示高亮浮层，发送中禁用；与本地上传共用单轮最多 8 个文件、4 张图片限制。
- 补充 Go 测试 `TestUploadImageStreamServesValidatedImageOnly`，前端新增 `AgentUploadImageThumbs.test.tsx`、`useAgentComposerDrop.test.tsx`，扩展 `OmniUploadButton.test.tsx` 并加入 Vitest 配置。
- 同步更新本地集成说明、架构总览、测试文档与当前状态。

## 验证

- `gofmt -l` 检查改动 Go 文件无输出；`go vet ./...` 与 `go test ./... -count=1` 全部通过。
- 前端 `pnpm typecheck`、`pnpm lint`、`pnpm test`（132 个测试文件、340 个用例）通过。
- 改动前端文件通过 Prettier 检查，`pnpm exec vite build` 通过。
- 未启动应用做真实桌面拖拽与缩略图人工验收，未创建 Git 提交。
