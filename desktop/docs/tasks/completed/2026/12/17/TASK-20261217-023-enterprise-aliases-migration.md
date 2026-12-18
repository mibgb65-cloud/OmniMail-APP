# 修复企业通讯录保存报错（旧表缺少别名列）

Completed

这是阶段性方案。最终接入方式见[263 企业通讯录自动同步与选人](TASK-20261217-024-263ea-mailbox-directory.md)，对应实现提交 `e6d76bf`。

## 需求和范围

点击「用邮箱账号同步」读取并预览成功后，「确认同步」提示「企业通讯录保存失败，请重新打开后再试」。

## 现状和方案

应用空间库已执行过 v30 迁移，但 `enterprise_members` 表早于别名列创建，迁移里的 `CREATE TABLE IF NOT EXISTS` 不会补列，写入 `aliases` 时报 SQL 错误，被服务层包装为通用内部错误。新增 v34 迁移在缺列时执行 `ALTER TABLE ... ADD COLUMN aliases TEXT NOT NULL DEFAULT ''`，保留原有目录。

## 实现与验证结果

- 新增 `internal/storage/enterprise_members_v34.go`：检查 `aliases` 列，缺失时补列并记录 v34；`migration_tail.go` 登记。
- 新增 `internal/storage/enterprise_members_v34_test.go`：模拟无别名列的旧表重新打开后补齐列与迁移版本。
- 用实际空间数据库副本验证：升级后对 178 位成员执行快照替换保存通过。
- 验证：`go vet`、`go test ./internal/storage ./internal/contacts/enterprise ./services` 通过，`task go:build` 生成开发版程序。界面点击验收需重启应用后确认；未提交 Git。
