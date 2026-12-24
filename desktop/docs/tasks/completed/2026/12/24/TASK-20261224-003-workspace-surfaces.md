# 工作空间菜单与操作弹窗轻量化

- 日期为 2026-12-24，状态为 Completed，尚未提交。
- 原始需求为「个人小窗，个人空间操作页面重做，改为轻盈感样式，与当前的总体ui相符合」。
- 原先空间入口展开时有明显描边，菜单选中色偏重。管理行缺少头像与邮箱数，启动偏好靠右悬空。新建与解锁使用带分隔线的通用弹窗，解锁内容另有嵌套卡片。
- 范围包括桌面端侧栏及窄栏空间入口、切换菜单、管理、新建和解锁弹窗。沿用现有交互状态、快捷键和后端调用。
- 计划复用空间标记与身份行、设置开关及表单控件，按 Scheme A 统一纸面、阴影、焦点和选中态，管理页启动偏好左右对齐，解锁支持自动聚焦和回车提交。
- 在 desktop/frontend 做格式、ESLint、TypeScript、Vitest、Node 测试、Vite 开发构建与差异检查。使用 Chromium 模拟工作空间数据，核对浅深色菜单、窄栏、单/多空间管理、新建折叠与展开、解锁，留存截图。

## 实现与验证

- 依照[设计规范](../../../../../architecture/DESIGN_SPEC.md)调整[空间入口与身份行](../../../../../../frontend/src/styles/space-switcher.css)和[菜单浮层](../../../../../../frontend/src/styles/space-popup.css)，共用头像、邮箱数和淡冰蓝选中态。默认个人空间徽标随主题取色。鼠标展开显示柔雾底，键盘导航显示内焦点。
- 管理、新建和解锁共用宽度上限 448px 的[弹窗纸面](../../../../../../frontend/src/styles/space-modal.css)。[管理列表](../../../../../../frontend/src/components/overlays/ProfileSwitchList.tsx)使用通栏启动开关。[解锁表单](../../../../../../frontend/src/components/overlays/ProfileUnlockForm.tsx)自动聚焦，回车沿用主按钮的校验和切换流程。
- Chromium 156 加载开发构建并使用模拟空间数据，逐张核对浅深色各 7 个状态。确认普通菜单、60px 窄栏右侧菜单、单空间和多空间管理、创建折叠及展开、解锁。验证方向键、Esc、启动偏好、创建并切换、PIN 显隐及回车提交。980×540 窗口下 21 个空间可纵向滚动，长名称无横向溢出。
- Node 22.19.0 下改动文件 Prettier、全前端 ESLint、Vitest 126 个文件 322 项、Node 192 项、vite build --minify false --mode development 和 git diff --check 均通过。改动源码最长 188 行。
- 全前端 tsc --noEmit 首次通过。复查时并行修改的 AddAccountModal.tsx 第 1 行存在未使用的 Button 导入，报 TS6133。按项目配置单独检查工作空间组件及依赖通过。在临时副本中仅将添加邮箱的 Modal、Sidebar 和 Directory 三个文件恢复到 HEAD，保留所有空间改动，再跑全前端 tsc --noEmit 通过。
- 验证限于浏览器演示环境，未启动桌面应用、连接真实工作空间或制作发布包。
