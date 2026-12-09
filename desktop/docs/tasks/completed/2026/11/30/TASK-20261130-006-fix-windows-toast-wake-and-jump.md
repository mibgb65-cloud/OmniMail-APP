# 修复 Windows 邮件通知唤醒与跳转

- 状态：Completed（代码已提交，自动化验收通过，本地 Alpha 已构建；未推送或线上发布）
- 原始需求：[Issue #25](https://github.com/mibgb65-cloud/OmniMail-APP/issues/25)：点击 Windows 通知时卡顿、窗口未唤醒、邮件未定位。
- 工作区：独立 `codex/fix-toast-jump`，基于 `origin/dev` 的 `707eed9`；本地 Alpha 不改动主分支。
- 根因：单实例判定晚于空间初始化；每条 Toast 启动 PowerShell；通知缺少可验证的激活 URI；窗口失去前台激活权限及静默启动的最大化标记；冷启动和实时路径没有统一、按空间隔离的邮件跳转。
- 方案：先拿单实例锁再初始化数据；Windows 直接使用纯 Go WinRT 并显式移交前台权限。通知仅携带不透明空间/账户/邮件 ID；待空间就绪或 PIN 验证成功后按账户校验邮件并定位。既有 mailto/EML/ICS 行为保留。
- 计划验证：补充 XML/权限映射、聚合、协议边界、几何及单实例时序 Go 单测、前端定位/PIN 用例；检查单文件 ≤ 200 行，执行 `task verify`。真实 Windows 通知中心及前后台/托盘焦点验证需由本地使用者完成。

## 实际改动

- 单实例判定前不执行数据目录、SQLite、凭据盒和后台服务初始化；第二实例移交前台权限，Wails 的消息专用窗口补充带超时的转发。主窗口先恢复 WebView2 显示，再申请置前，静默驻留时记住最大化状态。
- 纯 Go WinRT 取代 PowerShell 通知投递；运行时和 NSIS 注册并清理 `omnimail://`。单封和合并通知携带最新邮件的三个不透明 ID；测试及 MCP 通知只唤醒，激活参数不能触发退出等其他命令。
- 前端冷启动和实时事件共用导航；若需 PIN 则保留待跳转 ID，等空间切换与状态重载完成后再查询。后端重验空间、账户和邮件归属；定位时解除搜索、标签、文件夹等遮蔽，刷新并标记已读；邮件失效则回收件箱。

## 实际验证

- `task verify` 通过：Wails 绑定、Go/前端格式、ESLint、TypeScript、前端开发构建、161 个 Node 用例、28 个 Vitest 用例、`go vet`、Go 全量测试与开发 EXE。ESLint 保留既有 MCP Hook 依赖警告，无错误。
- 原生 WinRT 测试实际加载通知管理器、解析 XML 并创建 Toast 对象，但不提交系统通知；测试覆盖协议边界、旧关联、聚合、PIN/空间/账户越界、静默最大化策略和 StrictMode 冷启动。
- `makensis /PPO` 已核对协议注册和卸载宏，不生成安装包；变更的 50 个手写源码及测试文件均不超过 200 行。
- 未启动 GUI。尚待 Windows 真机使用通知中心点击验证前台、后台、最小化、关闭驻留托盘及静默启动场景。

## Windows 本地更新包

- 实现提交：`c8bca63`（`fix(windows): 修复邮件通知唤醒与跳转`）。从该提交执行 `task package:windows:alpha VERSION=v0.0.2-alpha.18`，NSIS `/WX` 打包成功。
- 主工作区产物：`dist/release/v0.0.2-alpha.18/OmniMail-windows-Setup-v0.0.2.alpha.18.exe`（8,041,320 字节）；产品版本 `v0.0.2-alpha.18`，PE 数字版本 `0.0.2.18`。未运行安装程序。
- SHA-256：`0cc18c302f45a7dae0396778473ad228df533a72287e1041ed5b8006aeaafb17`。已复核目标文件与同目录 `SHA256SUMS.txt` 一致。
- 签名：与 Alpha 17 一致的 `CN=OmniMail`（指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`），附 DigiCert SHA-256 时间戳。本机对新旧包均提示根证书不受信任；未更改系统信任设置。

关联：[架构说明](../../../../../architecture/OVERVIEW.md)
