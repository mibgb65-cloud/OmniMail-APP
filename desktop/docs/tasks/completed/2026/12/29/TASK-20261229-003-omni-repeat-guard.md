# Omni AI 批量重复操作与焦点收敛

- 状态为 Completed，日期为 2026-12-29，改动尚未提交。
- 原始需求为核对截图中 Omni AI 反复批量执行「查看所选资料」「搜索邮件」「切换页面」的引导问题并修正。
- 现象来自一次「跳转考勤」任务：上轮长答复引用了 28 封邮件，本次把这些全部标为「优先核对的本次编号」，模型对 `S1`–`S6` 批量调用 `read_selected_mail` 失败，随后连续提交 5 次相近检索，再交替用 `S15` 与真实邮件 ID 重复跳转同一目标，直到重复检测停止。

## 实现

- 焦点收敛：`partialSubjectRefs` 仅在上轮答复引用过的邮件中，按用户点名的主题片段匹配；过滤操作词、泛词和序数，唯一命中才视为单封，多封片段命中保留为多目标候选。自动承接的引用或已读数量超过上限（8）时不再全部列为优先核对，但保留已确认的单封焦点与整组/序数追问所需的旧候选清单。非旧版自动承接在无焦点且非用户自由补充时，不再把上轮整批候选填入「资料」；候选主题共享关闭时仍不泄露主题或存在性。
- 编号与目标：同时识别括号和裸编号，裸编号需有邮件语境；显式引用含失效编号时先本地澄清。`LastFocus` 使用上轮答复实际引用而非所有已读邮件；跨轮主题匹配限定最近一个命中轮次并跳过敏感、排除和部分完成记录。单封确认下仍允许读取所选资料，但阻止指向其他邮件的写入、回复预览和跳转；明确返回收件箱或列表的导航放行。
- 工具与提示：`read_selected_mail` 的声明和参数明确只接受本次所选资料的 M 编号（含小写纠错），S 编号或真实 ID 返回专用纠正信息并改走 `get_message`；提示与纠错反馈要求不批量读取候选、定位单封先做一次精准检索、结果不足再调整一次。统一 `search_messages` 与 `search_mailbox` 路由、`read_thread` 与旧 `get_thread` 优先关系、只读续接禁跳转、主题未共享说明、历史地址代号不可复用和按需停止翻页。同步修正 `get_message`、`ui_navigate`、`create_draft` 等工具参数说明。
- 重复检测：`callKey` 改为带任务的归一化方法，所有工具的 `mailId`、`replyToMailId`、`mailIds`、`read_thread.id` 均把本次资料编号与真实邮件 ID 归一；`ui_navigate` 定位邮件时只保留归一化后的 route 与 mailId，忽略被忽略字段。工作区参数解析同样支持大小写与编号别名，避免同一目标绕过写入幂等、跳过决定和连续重复检测。
- 补充单测 `TestPartialSubjectRefs`、`TestRecentFocusCapsBroadAutoCitation`、`TestCallKeyCanonicalNavigateRef`、`TestConflictingMailTargetGuard`、`TestReadSelectedRejectsSRefWithHint` 与服务集成用例 `TestOmniPartialSubjectFocus`、`TestOmniPartialSubjectGroupStaysMultiple`、`TestOmniBroadAutoFocusCleared`。
- 同步更新 [会话与确认](../../../../../decisions/ADR-009-omni-agent.md)、[执行模式](../../../../../decisions/ADR-011-omni-approval-modes.md)、[测试说明](../../../../../development/TESTING.md) 与 [MCP 工具参考](../../../../../development/MCP_TOOLS_REFERENCE.md)。

## 独立 QA 复核

- 第一轮四路独立只读 QA 分别覆盖焦点/记忆承接、工具参数与重复控制、提示词与工具描述、隐私与测试缺口；确认并修复了泛词误聚焦、已确认单封被上限清掉、混合编号、失效引用混合、引用来源跨轮串扰、`LastFocus` 取错集合、未映射新检索目标绕过单封确认、写入与跳转别名绕过重复检测、工具描述/检索路由冲突及若干提示词边界。
- 修复后再次独立复核焦点/隐私、工具方案/去重、提示词/文档/测试；继续修复了 `read_thread` 及往来代号未纳入单封冲突校验、日历工具邮箱 `ref` 误判、草稿默认模式与忽略字段误判、日程等价时间与草稿默认模式未归一、整组追问被已打开单封遮蔽、`asksTopicGroup` 泛词过宽、只读续接提示仍引导写入/预览、历史地址代号错配以及剩余工具描述口径。
- 最终复评进一步修复单一焦点 `Single` 为空时的写入冲突漏检、列表导航中英文词表、整组追问对“第一时间”等误判及数字/多封序数、日程更新显式清空与缺省保留区分、草稿与读信默认字段归一、会话记忆规划与摘录中的历史地址脱敏；将触及的前端手写文件整理至 200 行内。补充 `TestRecentFocusGroupFollowup`、`TestCallKeyDefaultsAndThreadAlias`、`TestReadOnlyContinuationPrompt`、`TestSanitizeHistoryAddresses`、`TestRedactHistoryAddressTokens` 与对应冲突/小写纠错断言。

## 验证

- `gofmt` 完成；改动与新增的手写源码及测试文件均不超过 200 行。
- `go test ./... -count=1`、`go vet ./...`、`go build ./...` 与 `git diff --check` 通过；前端 `pnpm exec prettier --check` 与 `pnpm exec tsc --noEmit` 通过。
- 未启动桌面应用，未执行 release 构建，未创建 Git 提交。
