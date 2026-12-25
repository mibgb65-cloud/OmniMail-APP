# ADR-012：切换开源协议至 AGPL-3.0-only 并引入宽泛再许可 CLA 与自动门禁

- **状态**：Accepted（2026-12-25）
- **决策主体**：Mimanchi / OmniMail Studio

## 1. 背景

OmniMail 早期采用 `MIT License` 发布至 `v0.0.3`。随着项目功能演进与社区关注度提升，需要建立长期可持续的开源治理与商业化保护边界：

1. 防止第三方在闭源改造或网络服务化分发后不回馈社区改进；
2. 确保项目权利主体（`Mimanchi / OmniMail Studio` 及其关联方、继承人与受让人）在未来拥有完整的协议演进自主权，包括双许可（Dual Licensing）、商业授权或按需切换闭源专有协议；
3. 避免在 PR 合入流程中因遗漏签署授权而产生历史版权权属风险。

## 2. 备选方案

1. **维持 MIT + 无 CLA**：社区零门槛，但无法约束闭源商用套壳，且无法阻止未来协议调整时的权属争议；
2. **AGPL-3.0-or-later + DCO（`Signed-off-by`）**：DCO 仅确认贡献者按当前协议提交，不授予项目方商业或闭源再许可权利；`-or-later` 会把未来 FSF 新版本协议的条款变化权让渡给外部；
3. **AGPL-3.0-only + 宽泛可再许可 CLA + GitHub Actions 自动门禁（选定）**：对外锁定 2007 年版 GNU AGPL v3.0 确定条款；对内通过 CLA 保留贡献者著作权并授予项目主体永久、不可撤销、可转让且可再许可的开源/商业/闭源权利；通过仓库自托管 GitHub Actions 将签署记录写入孤立分支 `cla-signatures`，零第三方外部数据库依赖。

## 3. 决策内容

1. **源码协议**：根目录 [`LICENSE`](../../../LICENSE) 切换为 GNU Affero General Public License v3.0，SPDX 标识统一锁定为 **`AGPL-3.0-only`**（不附带 `or any later version`），并同步更新 `README.md`、前后端包清单、桌面端内置法律/引导文案及 macOS/Linux 打包元数据。
2. **贡献者许可协议（CLA）**：新增根目录 [`CLA.md`](../../../CLA.md)（v1.0，中英概要 + 具约束力的英文正文），权利主体为 **Mimanchi / OmniMail Studio**（含关联方、继承人与受让人）；新增 [`CONTRIBUTING.md`](../../../CONTRIBUTING.md) 与 [`.github/PULL_REQUEST_TEMPLATE.md`](../../../.github/PULL_REQUEST_TEMPLATE.md)。
3. **自动化签署门禁**：
   - 新增 [`.github/workflows/cla.yml`](../../../.github/workflows/cla.yml)（负责 `pull_request` 必需状态检查 `CLA` 及 `issue_comment` 电子签署与自动重跑）；
   - 新增 [`.github/workflows/cla-prompt.yml`](../../../.github/workflows/cla-prompt.yml)（针对外部 Fork PR 通过 `pull_request_target` 仅读取元数据自动发表双语签署引导评论，绝不检出 PR 代码）；
   - 签署记录落盘于本仓库独立孤立分支 `cla-signatures` 的 `signatures/cla-v1.json`，白名单豁免仓库所有者 `mibgb65-cloud` 及自动化 Bot。
4. **品牌隔离与第三方依赖红线**：
   - OmniMail 名称、Logo 与官方品牌资产归 Mimanchi / OmniMail Studio 所有，不随源代码协议自动授权；
   - 新增第三方依赖与复用代码/素材仅限 `MIT` / `Apache-2.0` / `BSD` / `ISC` 等宽松商业友好协议，禁止未经维护者书面批准引入外部 `GPL` / `AGPL` 或无许可证内容。

## 4. 影响与后续跟进事项

- **不溯及既往**：`v0.0.1` ~ `v0.0.3` 及本次变更前的历史提交仍按既有 MIT 协议存在，新协议从本次变更合入后生效；
- **历史外部贡献者补签**：仓库历史中存在 2 位外部贡献者合入过 PR（`Ubanillx`、`vscoder-loong`），建议在 CLA 上线后邀请其补签 CLA，或在未来闭源/商业化前核查替换相关历史代码；
- **第三方 AGPL 资源清理待办**：[`desktop/frontend/src/assets/ai-models/ATTRIBUTION.md`](../../frontend/src/assets/ai-models/ATTRIBUTION.md) 当前包含 `AGPL-3.0` 协议的第三方 `Kettu` 图标资产（`LICENSE-kettu.txt`）；CLA 无法豁免第三方 AGPL 资源，若未来进行闭源分发、商业授权或上架 Apple App Store，必须先移除或替换该第三方 AGPL 素材；
- **远端生效前置条件**：需按分支工作流合入 `dev` → `test` → `prod`（GitHub 主页协议识别及 `issue_comment` / `pull_request_target` 触发器均依赖默认分支 `prod`），并在 GitHub Ruleset `protect-dev-test-prod` 中将 `CLA` 加入必需状态检查。
