# 修复 Foxmail 密钥测试在 CI 的路径比较

- 日期为 2027-01-03，状态为 Completed。
- PR #158 的 `verify` 在 Windows CI 的 `TestFoxmailKeyFileBoundary` 失败：`Scan` 遍历前会 `EvalSymlinks` 根目录，CI 临时目录解析后的路径与 `t.TempDir()` 原始字符串不一致，测试直接用原始根目录拼期望值。本地路径恰好一致，未复现。
- 期望路径改为先 `filepath.EvalSymlinks(filepath.Clean(root))` 再拼接，并用 `pathKey` 做 Windows 大小写无关比较；其余客户端测试只按相对或摘要断言，无需调整。

## 验证结果

- `go test ./internal/mailimport/clients/ -count=1`、`go vet ./internal/mailimport/clients/` 通过，`gofmt -l` 无输出。
- 推送后等待 PR #158 的 `verify` 复跑结果。

## 提交

- 测试修正提交见 `git log` 中 `test(import): 修正 Foxmail 密钥边界测试的根目录路径比较`。
