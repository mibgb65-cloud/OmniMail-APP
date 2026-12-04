# TASK-20261204-002 · Issue #55 日历邀请

- 状态：Completed
- 基线：远端 `dev`（`97902d1`），独立 worktree。
- 需求：桌面端日历邀请收发、独立日历视图、AI 非 `.ics` 日程提取。
- 当前行为：邮件已有邀请卡片与 RSVP，但持久化只保留少量字段，部分 JMAP 邮件无法识别，普通写信无会议邀请选项。
- 方案：复用邮件同步提交后的钩子、SQLite、现有发件队列与 Wails，不引入外部日历同步机制。附件仅包含后端第 3 节及之前；通过本地 OpenPencil CLI 对照页面 `154877538:31` 的四个亮暗画板，补齐界面结构、组件状态和对应入口。
- 验证：迁移幂等、时区/全天/坏数据、邀请 MIME、改期/取消/回执、草稿恢复与 JMAP 附件单测；执行桌面端 `task verify`。

## 交付核对

- 后端：v18 兼容新旧库、原邮件关联、邀请请求/回执、JMAP 限额拉取、保存对话框取消不落盘、发件队列撤销、日历事件查询及提醒去重。
- 前端：四栏日历工作台、周/月/议程、来源筛选、顶栏搜索与倒计时、写信邀请、列表与阅读器/Chat 状态、AI 提取后编辑/保存/导出/移除。
- `task verify` 通过：前端 172 项 Node 测试、74 项 Vitest 测试，Go 单测、`go vet` 和 Windows 开发构建；保留基线中 MCP 设置页的 Hook 依赖警告。
- 使用合成邮件、模拟模型和 SQLite 实库测试；未启动桌面应用、未使用真实邮箱或云端模型，未做跨平台系统通知和像素级实机验收。
- 发布范围：仅构建 Windows x64 本地 Alpha `v0.0.2-alpha.31`，不推送分支或标签，不发布 GitHub Release。
- 实现提交：`8fafc9fb02db0eec876e71b4ca6c222277e7bb5f`（`codex/issue-55-calendar-hub`）。

## 本地 Alpha 构建

- 命令：`task package:windows:alpha VERSION=v0.0.2-alpha.31`；从上述实现提交构建，Wails 绑定生成、前端生产构建、Go 编译及 NSIS `/WX` 均通过。
- 产物：`dist/release/v0.0.2-alpha.31/OmniMail-windows-Setup-v0.0.2.alpha.31.exe`（8,674,536 字节）；产品版本 `v0.0.2-alpha.31`，PE 固定文件版本 `0.0.2.31`。
- 产物 SHA-256：`31cb6037283cd9362b36391a234aee044f2b68335923c64474f53ba01485c0b4`，与同目录 `SHA256SUMS.txt` 一致。
- 安装包带 `CN=OmniMail` 本地自签名；Windows 验证报告根证书不受信任，没有修改系统信任设置。未执行安装或启动应用。

## 合入 dev 的兼容处理

- 合入前同步的 `origin/dev` 已由 Issue #64 使用 SQLite v18 存储账户代理。日历迁移顺延为 v19，并按代理表结构识别本地 Alpha 31 写入的早期日历 v18；两条升级路径都保留原数据。
- 新增两种 v18 升级及重复运行的回归测试；`go test ./internal/storage ./internal/outbox ./services` 通过。
- Alpha 31 产物对应早期实现提交，不包含合入时调整的 v19。任务编号调整为当天的 `002`，避免与已合入的账户代理任务 `001` 冲突。
