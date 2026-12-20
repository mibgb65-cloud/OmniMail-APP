# 直接读取本机 263EA 企业通讯录缓存

Completed

这是阶段性方案。最终接入方式见[263 企业通讯录自动同步与选人](TASK-20261217-024-263ea-mailbox-directory.md)，对应实现提交 `e6d76bf`。

## 需求和范围

员工希望不依赖经典 Outlook 中间窗口和 MA 管理员密钥，直接使用本机 263EA 企业通讯录客户端已登录的通讯录。

## 现状和方案

263EA 客户端把当前员工可见的通讯录 XML 写入 `%APPDATA%\EntAddr\EA.db`（加密 SQLite），并通过安装目录 `x64\SdbAccess_x64.dll`（`SdbAccess.SqliteDb` COM 组件）读写。逆向确认其内置口令可用于打开 `eabuser.addrxml`。新增本机同步入口：在 OmniMail 通讯录中读取当前邮箱在 263EA 缓存中的目录，解析后走现有预览、确认和版本校验流程保存到该邮箱企业目录。

## 实现计划

- 扩展 XML 解析支持 263EA 厂商 `<info type="closed|child">` 目录格式：部门层级路径、多部门合并、电话手机传真和职位映射。
- Windows 下通过客户端自带数据库组件读取当前邮箱的 `addrxml`；其他平台标记不可用。
- 企业通讯录增加「读取本机 263EA」入口，预览默认替换并提示移除人数。
- 补充 Go 与前端测试，更新操作说明和相关文档，执行 task verify。

## 实现与验证结果

- 解析：`internal/contacts/enterprise/vendorxml.go` 支持厂商 XML，部门按 `parent` 生成「公司 / 部门」路径，同邮箱多部门合并为「·」连接；`parse.go` 识别 `<info>` 目录；非企业部门节点（我的通讯录、邮件组）忽略；无效记录或重复记录拒绝。
- 读取：`local_windows.go` / `sdbcom_windows.go` 从注册表卸载项定位 263EA 安装目录，加载对应位数 `SdbAccess` 组件，按类型库虚表打开 `%APPDATA%\EntAddr\EA.db`，只读取当前邮箱的 `id` 与 `addrxml` 后立即关闭；`local.go` 负责统一解析与 `Local` 标记；`local_other.go` 在非 Windows 返回不可用。
- 服务与界面：`PreviewEnterpriseDirectory` 新增 `local` 来源，`GetEnterpriseDirectory` 返回本机缓存可用标记；`Directory.Local`/`Preview.Local` 进入生成的绑定；通讯录新增「读取本机 263EA」入口，预览默认按快照替换并显示移除人数；中英文文案补齐。
- 验证：使用本机 pnpm 12.6.0 执行 `task verify` 通过（格式、Lint、类型检查、前端 78 个文件 168 项测试、Go 全量测试与开发构建）。新增 4 项 Go 测试（厂商 XML、无效输入、预览标记、本机缓存集成）和 2 项前端测试；`TestLocalCacheIntegration` 已在本机 263EA 缓存上实测读取到 178 位成员（1 个缓存邮箱）。`git diff --check` 通过。
- 未完成：未启动应用做界面点击验收；未提交 Git。
