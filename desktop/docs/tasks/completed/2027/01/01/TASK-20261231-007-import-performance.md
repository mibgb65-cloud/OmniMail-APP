# TASK-20261231-007 本机邮件导入性能优化

状态：Completed

## 需求与现状

Foxmail 7.2 加密缓存改为本机解密后，首次导入 4,409 封邮件在隔离工作空间实测约 71 秒。性能采样显示：写入阶段约 40 秒（FTS5 逐封刷盘约 9 秒、提交时 WAL checkpoint 约 10 秒、会话匹配查询约 8 秒），读取阶段单线程约 29 秒（其中缓存校验的完整 MIME 解析约 14 秒、逐文件路径解析约 6 秒）；解密本身约 1.7 秒。

目标是在不改变导入结果、去重、会话归属、搜索索引和回滚语义的前提下，缩短 Foxmail 及同类本机邮件导入耗时，并补充可重复运行的性能对比数据。

## 实施计划

- 读取端：将 EML/EMLX/Foxmail 缓存文件的读取、解密和 Foxmail 缓存 MIME 预解析移出单线程 producer，按原顺序并行预取；避免每次打开文件重复解析完整符号链接路径，保留越界和文件变更校验。
- 写入端：将批量导入的 FTS 写入合并到批末一次提交，减少 FTS5 刷盘；按采样结果优化 WAL checkpoint 与会话匹配查询。
- 性能测试：补充可重复的导入基准测试，并用本机真实 Foxmail 数据记录优化前后对比数据。
- 完成定向测试、全量 Go 检查及任务记录归档。

## 预期验证

- 对比优化前后隔离工作空间真实数据导入耗时、各来源计数和附件/正文完整性。
- 合成基准覆盖 HTML、附件、回复会话等路径；验证搜索、会话、去重、重复导入和回滚测试通过。
- 定向测试、`go test ./...`、`go vet ./...` 和开发构建通过。

## 实际改动

- 读取端：新增 `producer_prefetch.go`，对连续的 EML/EMLX/Foxmail 缓存文件按原顺序并行预取（读取、解密，Foxmail 缓存复用 MIME 预解析结果），窗口为 2×worker、总字节上限 64MB；回退文字索引时丢弃预解析。`clients/files.go` 去掉逐文件 `EvalSymlinks`，保留 `OpenInRoot` 越界拒绝、`Lstat` 普通文件及 `SameFile`/大小/修改时间校验，并补充替换文件与父目录为符号链接的测试。
- 写入端：FTS 记录改为批末 CTE 批量写入（每 200 条，`insertImportedSearch`）；默认批大小 100→300、文本批上限 16→24MB；导入写入使用独立连接临时关闭自动 WAL checkpoint，结束时执行 `PASSIVE` checkpoint 并恢复原值（`writer_tx.go`）。
- 会话匹配：判重索引预加载和增量刷新时维护 RFC→thread 映射（`dedup_threads.go`），`ResolveOrCreateThread` 优先内存命中，未提供映射时仍走 SQL。
- 测试与基准：新增 `import_perf_test.go` 合成基准（80 封 HTML+PDF 附件+回复）、`clients/files_test.go`、`mailproto/thread_cache_test.go`；适配 `commitPreparedBatch` 新签名。

## 验证结果

- 真实 Foxmail 7.2 数据（4,409 个文件，只读源，隔离临时工作空间，4 worker）：
  - 优化前 71.50s；优化后 45.30s，缩短 36.7%（1.58x）。
  - 导入结果一致：imported=3802、updated=0、skipped=606、missing=1、incomplete=3、textOnly=0、failed=0、unavailable=0；分来源 hih6gryd 为 667/30，qi5tyj7l 为 3135/576/1/3。
  - 阶段采样：写入 `commitPreparedBatch` 约 40.2s→26.5s；读取由单线程约 29.1s 改为并行预取；解密约 1.7s 不变。
- 合成基准 `BenchmarkImportSynthetic`（80 封/次，Windows 本机文件 I/O 波动明显）：
  - 优化前 `-benchtime=3x -count=3`：491.6 / 432.3 / 406.9 ms/op（中位数 432.3ms，约 185 封/秒）。
  - 优化后 `-benchtime=10x -count=3`：395.4 / 423.9 / 398.3 ms/op（中位数 398.3ms，约 201 封/秒）。
  - 小批量合成样本收益约 8%；真实大批量导入受益于 WAL 与会话查询优化更明显。
- 校验：`go test ./internal/mailimport/... ./internal/mailproto/... -count=1`、`task go:vet`、`task go:test`、`task go:build` 通过，`gofmt -l` 无输出。未改动前端；`task verify` 因本机 pnpm 11.25.0 与前端锁定 12.6.0 不一致无法进入该步骤。

## 验证范围

- 真实数据只读源文件，未写入真实配置或数据库；导入在隔离临时工作空间执行，未启动应用、未提交、未制作发布包。
- 真实数据对比为同一机器单次前后运行，未做多轮统计；合成基准受本机 I/O 波动影响，作为回归基线。
- 并行预取限制 4 worker、窗口 2×worker、64MB 字节上限以控制内存；未调整 FTS automerge 等全局配置。

## 关联文档

[本机邮件导入](../../../../../product/OUTLOOK_PST.md) · [当前状态](../../../../../plans/CURRENT.md)
