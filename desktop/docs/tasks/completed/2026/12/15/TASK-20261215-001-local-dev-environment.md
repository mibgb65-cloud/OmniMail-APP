# Windows 本机开发环境配置

状态 Completed

需求为配置 OmniMail 完整开发环境。本记录仅涉及 desktop 端的工具、依赖及本机配置。

当前默认 Node 24 和 Go 1.26，缺少 Task 与 Wails CLI。按 .nvmrc、go.mod 和构建指南配置项目专用工具版本，安装锁定依赖，执行 wails3 doctor 和 task verify，检查开发版程序。

关联文档 [构建指南](../../../../../development/BUILD.md) 。

已用本机 PowerShell 环境脚本加载 Go 1.27.4、Node.js 22.19.0、pnpm 12.6.0、Task 3.53.1 和 Wails 3.1.0。安装锁定依赖，检测到 WebView2，执行 `go mod verify`、`wails3 doctor`、`task verify` 全部通过。前端 188 项 Node 测试、108 项 Vitest 测试与 28 个 Go 包的测试通过，生成 `desktop/bin/omnimail.exe`。

应用启动、账号联调和发布打包未执行。

本机工具链和构建结果已核验，本次归档开发环境验证记录。
