# 版本更新文档（Release Notes）

本目录维护 OmniMail 每个正式生产版（`prod` → `vX.Y.Z`）与测试预发布版（`test` → `vX.Y.Z-beta.N`）的官方更新说明，也是 **GitHub Release 发布页正文**与**客户端更新提示浮层**的内容来源。

## 已发布版本索引

| 版本标签 | 发布日期 | 通道 | 对应分支 | 安装包文件名 | 更新说明 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| [`v0.0.4`](v0.0.4.md) | 2026-12-30 | `Stable` | `prod` | `OmniMail-windows-Setup-v0.0.4.exe` / `OmniMail-macos-universal-v0.0.4.dmg` / `OmniMail-linux-{amd64,arm64}-v0.0.4.{deb,pkg.tar.zst,AppImage}` | [查看更新说明](v0.0.4.md) |
| [`v0.0.3`](v0.0.3.md) | 2026-12-20 | `Stable` | `prod` | `OmniMail-windows-Setup-v0.0.3.exe` / `OmniMail-macos-universal-v0.0.3.dmg` / `OmniMail-linux-{amd64,arm64}-v0.0.3.{deb,pkg.tar.zst,AppImage}` | [查看更新说明](v0.0.3.md) |
| [`v0.0.2`](v0.0.2.md) | 2026-12-09 | `Stable` | `prod` | `OmniMail-windows-Setup-v0.0.2.exe` / `OmniMail-macos-universal-v0.0.2.dmg` / `OmniMail-linux-{amd64,arm64}-v0.0.2.{deb,pkg.tar.zst,AppImage}` | [查看更新说明](v0.0.2.md) |
| [`v0.0.2-beta.5`](v0.0.2-beta.5.md) | 2026-12-07 | `Beta` | `test` | `OmniMail-windows-Setup-v0.0.2.beta.5.exe` / `OmniMail-macos-universal-v0.0.2.beta.5.dmg` / `OmniMail-linux-{amd64,arm64}-v0.0.2.beta.5.{deb,pkg.tar.zst,AppImage}` | [查看更新说明](v0.0.2-beta.5.md) |
| [`v0.0.2-beta.4`](v0.0.2-beta.4.md) | 2026-12-03 | `Beta` | `test` | `OmniMail-windows-Setup-v0.0.2.beta.4.exe` / `OmniMail-macos-universal-v0.0.2.beta.4.dmg` / `OmniMail-linux-{amd64,arm64}-v0.0.2.beta.4.deb` | [查看更新说明](v0.0.2-beta.4.md) |
| [`v0.0.2-beta.3`](v0.0.2-beta.3.md) | 2026-12-02 | `Beta` | `test` | `OmniMail-windows-Setup-v0.0.2.beta.3.exe` / `OmniMail-macos-universal-v0.0.2.beta.3.dmg` | [查看更新说明](v0.0.2-beta.3.md) |
| [`v0.0.2-beta.2`](v0.0.2-beta.2.md) | 2026-12-01 | `Beta` | `test` | `OmniMail-windows-Setup-v0.0.2.beta.2.exe` / `OmniMail-macos-universal-v0.0.2.beta.2.dmg` | [查看更新说明](v0.0.2-beta.2.md) |
| [`v0.0.2-beta.1`](v0.0.2-beta.1.md) | 2026-11-30 | `Beta` | `test` | `OmniMail-windows-Setup-v0.0.2.beta.1.exe` / `OmniMail-macos-universal-v0.0.2.beta.1.dmg` | [查看更新说明](v0.0.2-beta.1.md) |
| [`v0.0.1`](v0.0.1.md) | 2026-11-27 | `Stable` | `prod` | `OmniMail-windows-Setup-v0.0.1.exe` | [查看更新说明](v0.0.1.md) |

> **命名说明**：测试版 Git 标签使用连字符（`vX.Y.Z-beta.N`），对应的安装包文件名使用点号（`vX.Y.Z.beta.N`）。

---

## 发版文档编写与机器人发布规范

1. **先入库文档，再推送标签（CI 门禁）**：
   - 计划在 `test` 发布 `vX.Y.Z-beta.N` 或在 `prod` 发布 `vX.Y.Z` 前，必须先在本目录新建同名文件 `desktop/docs/releases/<tag>.md`，并在上方索引表追加一行；
   - 通过纯文档分支提交合并请求（MR）合入目标环境分支。纯文档合并请求会自动走轻量的链接核验通道，无需等待编译和测试；
   - `.github/workflows/release.yml` 收到标签推送后，会检查 `desktop/docs/releases/<tag>.md` 是否存在且非空，缺失时直接拒绝打包。
2. **自动创建与发布 GitHub Release**：
   - 标签推送后，由 `github-actions[bot]` 自动完成 `task verify`、Windows / macOS / Linux 三平台安装包构建与 `SHA256SUMS.txt` 生成，并读取 `desktop/docs/releases/<tag>.md` 作为 `--notes-file` 创建和发布 GitHub Release（测试版标为 `Pre-release`，正式版标为 `Latest`），无需在网页端手动创建。
3. **本地开发版（`alpha`）免写文档**：
   - `dev` 分支本地自测使用的 `vX.Y.Z-alpha.N` 不触发线上打包，无需在本目录创建发布文档。
4. **排版与客户端高亮提取约定**：
   - 文档顶部建议放置 3–5 条以 `- ` 开头的核心更新要点。客户端内置更新器（`extractReleaseHighlights`）会扫描全文并提取前 5 条列表项（若无列表项则回退提取前 5 段正文），展示在顶栏更新提示浮层与升级弹窗中。
