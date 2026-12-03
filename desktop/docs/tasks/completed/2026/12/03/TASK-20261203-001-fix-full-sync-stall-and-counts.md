# TASK-20261203-001 修复全量历史同步停滞与列表计数口径

- 状态：Completed
- 原始需求：[Issue #62](https://github.com/mibgb65-cloud/OmniMail-APP/issues/62)
- 范围：桌面端历史回填、同步任务、事件和本地列表；不改数据库结构。
- 修复前：QQ 类 IMAP 服务拒绝空前段 UID 区间时，回填可能卡在旧检查点。进度文案混用当前文件夹和全账户计数，深滚时已回填的邮件不能及时出现在列表。
- 实现提交：后端 `d7cbe19b45ceaed188af3e163aa88d00476b2ade`；前端 `e52d23c2437f970d0c83fa8c28af34d6cc18045b`；第 2 轮集成 `6814387fd5155512e5e44ce90c8767586bb89fb6`。
- 关联文档：[任务记录规范](../../../../README.md) · [桌面端架构](../../../../../architecture/OVERVIEW.md)

## 实际改动

- 后端：按服务器序号确定最早可见 UID，按分片持久化连续检查点；断连不跨未确认 UID，连续三次无进展后明确报错；以 `historyFolders` 通知历史变更，列表读失败不再伪装成末页。
- `currentFolderSynced` 按与列表一致的本地 `messages.folder` 统计，包含由规则路由进来的邮件；`currentFolderTotal` 以映射到该文件夹的远端邮箱总数为基础，已知总数小于本地计数时抬齐，进度不代表远端已穷尽。
- 审查返工：普通首轮和增量以有界预算处理持续空正文或单封损坏；同一分片仅复查一次限定 UID 区间，取消不重连。前端保留并发 `loadMore` 新增页和深尾游标，统一使用分页大小常量。
- 前端：稳定订阅事件，运行态每 4 秒单飞对账；历史事件让深滚列表和页脚静默刷新，保留滚动状态和选中项。中英文区分当前文件夹、全账户、退避与后台同步状态。

## T3 集成验证

- 首轮在基线本地 IMAP 夹具复现 `BAD invalid UID range`，并通过真实 Go/Wails 事件序列化及 JS Runtime 分发验证 `historyFolders`。第 2 轮重生成 Wails 绑定，三个可选字段仍与前端类型一致。
- 第 2 轮 Windows `task verify` 全流程通过：Node 171 项、Vitest 70 项通过。无缓存 Go 全量 26 包、445 项通过（312 个顶层测试、133 个子测试）；另跑返工重点 Go 16 项和前端并发 2 项，均通过。macOS 与 Linux 的 amd64、arm64 纯 Go 交叉 `vet`、`build` 均通过。
- 未连接真实用户 QQ 邮箱；未运行原生 WebView、macOS/Linux 原生测试、Linux DEB 打包或远端 GitHub Actions。未推送、未发布。
