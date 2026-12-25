# 参与 OmniMail 贡献

感谢你关注并参与 OmniMail 的共建！提交 Issue 或 Pull Request 前，请先阅读本指南。

## 1. 哪些贡献最受欢迎

- **Bug 修复、邮局兼容性修复、跨平台适配（Windows / macOS / Linux / Android）与文档改进**：欢迎直接提 PR（如有对应 Issue 请在描述中关联）。
- **新功能、重大 UI 调整、架构变更或新增外部依赖**：建议先在 Issue 中讨论并确认方案，避免大面积返工或与既有方向冲突。

## 2. Pull Request 提交流程

1. Fork 本仓库，并从最新的 **`dev`** 分支切出特性或修复分支（切勿基于 `test` 或 `prod`）：
   ```bash
   git switch -c feat/your-feature origin/dev
   ```
2. 保持改动聚焦，遵守 [AGENTS.md](AGENTS.md) 与 [桌面端编码规范](desktop/docs/development/CODING_RULES.md)（手写前后端源码单文件不超过 `200` 行，新增外部输入须在可信边界校验，严禁提交账号令牌或真实邮件内容）。
3. 提交前在本地运行全量校验：
   ```bash
   task verify
   ```
   涉及 UI 改动时，建议同时核对浅色与深色主题，并在 PR 描述中附上修改前后的对比截图。
4. 将 Pull Request 的目标分支设为 **`dev`**（`test` 与 `prod` 仅用于版本晋级与发版，详见 [Git 与分支晋级工作流](desktop/docs/development/GIT_WORKFLOW.md)）。
5. **签署贡献者许可协议（CLA）**：首次提交 PR 时，自动化检查机器人会在 PR 下方贴出 [OmniMail 贡献者许可协议（CLA）](CLA.md) 链接。阅读确认后，按机器人指引在 PR 下回复指定英文确认语即可完成电子签署（同一仓库只需签署一次；签署记录将永久归档于本仓库 `cla-signatures` 分支的 `signatures/cla-v1.json`）。
6. **等待门禁与评审通过**：所有 PR 均须通过 `CI / verify` 与 `CLA` 门禁检查，并由维护者审阅确认后合入 `dev`。

## 3. 开源协议、CLA 与合规红线

- **开源协议（`AGPL-3.0-only`）**：本仓库源代码依据 [GNU Affero General Public License v3.0（仅限 3.0 版本）](LICENSE) 发布。如需商业授权或闭源分发许可，请联系维护者（Mimanchi / OmniMail Studio）。
- **贡献者许可协议（CLA）**：签署 [CLA.md](CLA.md) 后，你仍保留自己所提交代码的著作权；同时你向 **Mimanchi / OmniMail Studio**（及其关联方、继承人与受让人）授予永久、全球、免版税、不可撤销、可转让且可再许可的著作权与专利许可，使项目方能够按 `AGPL-3.0-only`、其他开源协议、双许可或商业/闭源专有协议分发和再许可整体作品。
- **第三方依赖与代码复用红线**：未经维护者在 Issue 中提前确认，请勿新增第三方依赖；新增依赖与复用代码/素材**仅限 MIT / Apache-2.0 / BSD / ISC 等宽松商业友好协议**，严禁引入外部 GPL / AGPL / 强传染性协议或无明确许可证的代码与素材。
- **商标与品牌边界**：OmniMail 名称、Logo 及官方品牌资产归 **Mimanchi / OmniMail Studio** 所有，不随源代码协议自动授权；任何修改后的衍生分发不得冒用官方名义或误导用户。

## 4. AI 辅助开发规范

欢迎使用 AI 编程助手辅助开发，但提交 PR 前必须满足以下底线：

- 亲自审阅、理解并在本地验证 diff 中的每一行变更，确保 `task verify` 通过；
- 禁止提交未经实测、偏离仓库约束或顺带大面积无关改动的生成式低质 PR；
- 提交信息、PR 描述与必要注释保持简洁客观，默认使用简体中文。
