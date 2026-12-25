# TASK-20261225-001：切换开源协议至 AGPL-3.0-only 并落地 CLA 贡献治理与自动门禁

- **状态**：Completed
- **端域**：`desktop/`（含仓库根目录协议、CLA、贡献指南与 GitHub Actions 治理配置）
- **日期**：2026-12-25
- **分支 / 工作树**：`chore/agpl3-and-cla`（独立工作树 `OmniMail-APP-worktrees/chore-agpl3-cla`，基于 `origin/dev` `c09500ba`）
- **实现提交**：`f22c1d78`（`chore(license): 切换开源协议至 AGPL-3.0-only 并落地 CLA 治理与自动门禁`）

## 1. 原始需求与范围

将仓库开源许可由 `MIT License` 切换为 `GNU Affero General Public License v3.0 (AGPL-3.0-only)`，并落地与 Kettu 同规格的开源治理体系：

1. 版权与 CLA 权利主体：`Mimanchi / OmniMail Studio`（含关联方、继承人与受让人）；
2. CLA 签署证据存放于本仓库孤立分支 `cla-signatures` 的 `signatures/cla-v1.json`；
3. 全仓替换 MIT 文案与打包元数据，新增 `CLA.md`、`CONTRIBUTING.md`、PR 模板、CLA 自动门禁工作流、CI 纯文档快通道更新与 ADR-012。

## 2. 实际改动

### 根目录协议、CLA 与贡献治理
- [`LICENSE`](../../../../../../../LICENSE)：替换为官方 GNU Affero General Public License v3.0 全文（34,523 字节）。
- [`CLA.md`](../../../../../../../CLA.md)：新增 v1.0 贡献者许可协议（中英概要 + 英文法律正文），明确贡献者保留著作权并向 `Mimanchi / OmniMail Studio` 及其关联方、继承人与受让人授予永久、全球、免版税、不可撤销、可转让、可再许可的著作权与专利许可，覆盖 `AGPL-3.0-only`、其他开源协议、双许可及商业/闭源专有协议。
- [`CONTRIBUTING.md`](../../../../../../../CONTRIBUTING.md)：新增贡献指南，明确分支提交流程、CLA 签署方式、商标品牌边界，以及“新增第三方依赖与复用代码仅限 MIT/Apache-2.0/BSD/ISC 等宽松商业友好协议，禁止外部 GPL/AGPL 或无许可证代码”红线。
- [`README.md`](../../../../../../../README.md)：更新 License Badge 为 `AGPL-3.0-only`，补充参与贡献中的 CLA 签署指引，重写“开源协议与商标声明”章节。
- [`package.json`](../../../../../../../package.json) 与 [`desktop/frontend/package.json`](../../../../../../frontend/package.json)：新增 `"license": "AGPL-3.0-only"`。

### GitHub Actions 自动化门禁与模板
- [`.github/workflows/cla.yml`](../../../../../../../.github/workflows/cla.yml)（194 行）：基于 `actions/github-script@v9`，监听 `pull_request` 与 `issue_comment`，核验 PR 发起人与全部 commit 作者的 CLA 签署状态，支持回复固定英文确认语完成电子签署并自动提交至孤立分支 `cla-signatures` 的 `signatures/cla-v1.json`，白名单豁免 `mibgb65-cloud` 及 Bot，签署后自动触发 `CLA` 检查重跑。
- [`.github/workflows/cla-prompt.yml`](../../../../../../../.github/workflows/cla-prompt.yml)（108 行）：针对外部 Fork PR 通过 `pull_request_target` 仅读取元数据自动发表双语签署指引评论（不检出 PR 代码，确保安全边界）。
- [`.github/workflows/ci.yml`](../../../../../../../.github/workflows/ci.yml)：纯文档快通道正则纳入 `CLA.md`、`CONTRIBUTING.md`、`NOTICE` 与 `.github/PULL_REQUEST_TEMPLATE.md`。
- [`.github/PULL_REQUEST_TEMPLATE.md`](../../../../../../../.github/PULL_REQUEST_TEMPLATE.md)：新增 PR 模板，包含 `task verify` 核对项、CLA 签署指引与禁止外部强传染/无协议代码自检勾选。

### 桌面端协议文案、测试与打包元数据
- [`desktop/frontend/src/data/legalDocsZh.ts`](../../../../../../frontend/src/data/legalDocsZh.ts) 与 [`desktop/frontend/src/i18n/legalDocsEn.ts`](../../../../../../frontend/src/i18n/legalDocsEn.ts)：将用户协议第 1 条与第 6 条中的 MIT 许可更新为 `GNU AGPL-3.0-only`。
- [`desktop/frontend/src/i18n/zh/onboarding.ts`](../../../../../../frontend/src/i18n/zh/onboarding.ts) 与 [`desktop/frontend/src/i18n/en/onboarding.ts`](../../../../../../frontend/src/i18n/en/onboarding.ts)：更新首次引导条款承诺为 `AGPL-3.0-only`。
- [`desktop/frontend/src/i18n/legalDocs.test.ts`](../../../../../../frontend/src/i18n/legalDocs.test.ts)：补充中英文用户协议包含 `AGPL-3.0-only` 的回归断言。
- [`desktop/build/darwin/Info.plist.tmpl`](../../../../../../build/darwin/Info.plist.tmpl)、[`desktop/build/linux/build-linux-packages.sh`](../../../../../../build/linux/build-linux-packages.sh)、[`desktop/build/windows/info.json`](../../../../../../build/windows/info.json)、[`desktop/build/windows/installer/omnimail.nsi`](../../../../../../build/windows/installer/omnimail.nsi)：对齐 `AGPL-3.0-only` 与 `Mimanchi / OmniMail Studio` 版权声明。

### 文档与架构决策
- [`desktop/docs/decisions/ADR-012-agpl3-and-cla-governance.md`](../../../../../decisions/ADR-012-agpl3-and-cla-governance.md) 与 [`desktop/docs/decisions/README.md`](../../../../../decisions/README.md)：记录本次协议切换与 CLA 治理决策，并登记历史贡献者补签及第三方 `Kettu` AGPL 图标在未来商业化/闭源前替换的跟进项。
- [`desktop/docs/development/GIT_WORKFLOW.md`](../../../../../development/GIT_WORKFLOW.md)：同步说明 `CLA` 门禁、纯文档快通道扩展范围及 `cla-signatures` 存档机制。

## 3. 验证结果

- **全仓 MIT 残留核查**：`git grep -n -w "MIT"` 确认除历史选型记录（`ADR-005` 提及 TipTap 为 MIT）及第三方图标归属文件（`ATTRIBUTION.md`、`LICENSE-ccswitch.txt`、`LICENSE-lobehub.txt`）外，已无项目自身 MIT 残留。
- **工作流脚本与链接校验**：Node.js 语法校验 `.github/workflows/cla.yml` 与 `.github/workflows/cla-prompt.yml` 全部通过；全部新增/修改 Markdown 相对链接校验通过；修改与新增手写代码及工作流文件均控制在 200 行以内。
- **全量质量门禁 `task verify`**：通过（退出码 `0`，耗时 `8m37s`）：
  - `gofmt` 与 `prettier --check .` 通过；
  - `eslint .` 与 `tsc --noEmit` + `vite build` 通过；
  - Node 测试 `192/192` 通过，Vitest `126` 个测试文件 / `323/323` 用例通过（含新增的 `AGPL-3.0-only` 法律文案断言）；
  - `go vet ./...` 与全量 `go test ./...` 全部通过。

## 4. 未验证事项（需上线后远端执行）

- GitHub 远端 PR 实测触发 `CLA` / `CLA Prompt` 自动评论、评论签署写入 `cla-signatures` 分支与自动重跑（需合入默认分支 `prod` 后在 GitHub 环境验证）；
- GitHub Ruleset `protect-dev-test-prod` 新增 `CLA` 必过检查项配置；
- 联系历史外部贡献者（`Ubanillx`、`vscoder-loong`）补签 CLA。
