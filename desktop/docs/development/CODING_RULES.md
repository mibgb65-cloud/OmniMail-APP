# 编码规范

- Go 服务处理本地能力；React 组件处理呈现和交互。不得通过前端直接保存邮箱凭据，也不得把邮箱数据写入日志。
- 绑定方法是输入校验边界。新增输入应定义类型、格式和长度，验证失败时只返回对用户有用且不含敏感数据的信息。
- Go 用 gofmt，前端使用严格 TypeScript、ESLint 和 Prettier。可用 `task format` 统一格式化。
- 前后端手写代码文件（含 `.go`、`.ts`、`.tsx`、`.css` 等）单个不超过 200 行；目录结构采用按业务模块和职责分层的树状文件夹设计，合理拆分组件、状态、样式与数据定义。
- 手写源码使用 UTF-8 无 BOM；生成绑定不作为手写代码修改。
- 通用 UI 图标使用共享的 `Icon`（Heroicons 24 Outline，1.5 描边），保留设计所需的显示尺寸；「全部已读」双勾按专用设计稿使用 1.8 描边。品牌资源继续使用独立的 `BrandLogo` / `ProviderIcon`。在图标按钮上保留明确的无障碍名称。
- 桌面端业务组件通过 [components/ui](../../frontend/src/components/ui/) 使用 Button、Input、Label、Textarea 和 Kbd，优先选用已有变体与公共组合。提交按钮显式设置 `type="submit"`。新增控件沿用 [现有主题](../../frontend/src/styles/ui.css)，业务 CSS 在对应的 [分组清单](../../frontend/src/styles/groups/) 注册，详见 [ADR-006](../decisions/ADR-006-desktop-ui-components.md)。
- 前端业务代码禁止使用原生 `<select>`、`<option>`、`<input type="checkbox">` 与 `<input type="radio">`（自定义封装组件内部无障碍隐藏层除外），统一使用 `CustomSelect`、`Checkbox`、`ToggleSwitch` 等去原生化自定义控件（由 ESLint 与前端单测强制门禁）。
