# 测试与质量门

| 命令 | 用途 |
| --- | --- |
| `task test` | 生成最新 Wails 绑定和前端产物，运行前端与 Go 单元测试 |
| `task verify` | 安装锁定依赖、检查 Go 与前端格式、运行 ESLint / TypeScript / Vite 构建、前端与 Go 单元测试、`go vet` 与开发构建 |

## 自动化测试覆盖

- **联系人对话视图（#17）**：Go 单元测试覆盖中英文回复引用与尾部签名剥离（`internal/mailproto`）、SQLite v13 `message_participants` 迁移回填与触发器同步（`internal/storage`）、以及联系人多邮箱别名合并、3 人群聊自动识别与抄送增量提示、机器通知分流与待回复问题提取（`internal/chatview`）；Node 与 Vitest 覆盖前端对话聚合、AI 待回复勾选带入胶囊回复框及携带 `replyToMailId` 发送闭环。

- **邮件验证码**：`go test ./internal/otp -bench . -benchmem` 在 `desktop/` 下运行四语合成语料、HTTP 模拟契约及性能基准。`task verify` 同时覆盖 v11 到 v12 迁移、通知分流、普通摘要守卫、设置与复制交互。人工验收需使用测试账号及合成邮件，检查 Clairic 返回的 `usage.passes`、Windows/macOS 原生通知、剪贴板与亮暗主题。

- **JMAP**：本地 HTTP 模拟服务器验证匿名 Session 发现及重定向、Bearer/Basic 鉴权、四步探测、SSE 心跳超时与轮询降级、Blob 流式读取和发信结果不确定时停止重试。SQLite 测试验证升级后保留原账户、邮件附件和 MCP 记录，并覆盖远端 ID 去重、游标过期重对齐、离线回写和会话统计。Vitest 覆盖 Fastmail 默认参数、Basic 表单及同步状态浮层。测试不要求真实邮箱或凭据。

- `task frontend:test` 依次运行 Node 原生测试及 Vitest/jsdom 点击测试。全部已读覆盖零未读禁用、50/51 封边界、账户和文件夹作用域、主色确认按钮及 6 秒撤销。Go 测试使用本地数据库、模拟 IMAP 对话和注入的通知发送函数，不访问真实邮箱或系统通知中心。

- **前端单元测试（`task frontend:test`）**：覆盖中英双语词典键与占位符完备性、统一英文术语表与翻译品牌边界、英文读信工具栏响应式折叠槽位、轻量贴标签/原地管理浮层的三态判据与视口翻转定位及无全局删除按钮门禁、顶栏同步状态机解耦与后台/单账户同步收尾收敛判据、写信内联 AI 生成态协同锁定与抢停隔离及替换/追加采纳闭环、全站邮箱账户选择器收起态真实邮箱副标题判据、图片悬停预览和单一灯箱开合、切图、缩放、本地 MCP 回环端点归一化与四合一客户端接入配置生成及 `McpSendApprovalDock` 多条翻页/批准/在写信窗编辑/拒绝交互闭环、滚动边界与回顶轻胶囊阈值、全仓零原生下拉/单复选框门禁与嵌套 Portal 浮层交互判据、SPF/DKIM/DMARC 安全横幅分色与信任状态，以及 Heroicons 的 SVG 规格和关键图标映射；不启动原生窗口。

- **纯 Go 单元测试（离线可重复执行）**：覆盖桌面引导与双轨版本号解析（`desktop`）、DPAPI 凭据盒与 Argon2id PIN 锁及 HTML/CSS 净化（含可逆远程背景图拦截还原）（`internal/security`）、SQLite WAL 21 表（含 v8 本地 MCP 迁移幂等与级联删除）与 Zstd CAS 存储（`internal/storage`、`internal/profilemgr`）、10 家服务商解析与 CJK 解码及 `.ics` 冲突检测（`internal/mailproto`、`internal/oauth`）、Muse Mail `http/1.1` ALPN 与系统代理隧道/阶段脱敏诊断/WebView2 虚表与自动关窗生命周期（`internal/musemail`）、幂等同步与 FTS5 混合检索（`internal/syncer`）、RFC5322 BCC 零头泄露与零网络真撤回（`internal/outbox`）、本地 Streamable HTTP MCP 回环/Host/Origin/锁屏/暂停守卫与工具敏感分级脱敏及发信审批/受控直发限流（`internal/mcpserver`）、联系人/黑名单/规则干跑/防循环自动回复（`internal/contacts`、`internal/rules`）、5 步 `PrivacyGuard` 与脱敏诊断包（`internal/ai`、`internal/diagnostics`）。
- **可选真实邮局非破坏性协议验证（`//go:build live`）**：在配置本地临时环境变量 `OMNIMAIL_LIVE_ACCOUNTS_FILE` 时，可在 `desktop/` 下执行 `go test -tags=live ./internal/syncer ./internal/outbox` 进行只读 `BODY.PEEK[]` 多邮局连通验证（严禁在仓库内写入任何真实账号或凭据）。

## 收发性能

- 在 `desktop/` 运行 `go test ./internal/outbox ./internal/syncer -run 'Test(SlowMailboxDoesNotBlockOtherAccounts|ConcurrentDeliveryLimitAndSessionClose|IMAPInboxPublishesCommittedBatchBeforeNextFetch|IMAPSmallIncrementalDiscovery|IDLECanUseReservedSlotWhileFullSyncWaits|IMAPTruncatedAttachmentIsNotPublished|IMAPLargeMailFetchesBodyBeforeAttachment|SMTPTransferWaitsForFinalReply)'`，覆盖本地模拟的收发调度、附件落盘和确认时序。
- 在 `desktop/` 运行 `go test ./internal/outbox ./internal/syncer -run '^$' -bench 'Benchmark(QueuedMIME20MiB|IMAPAttachmentDecode)$' -benchmem -benchtime=5x -count=3`。Windows x64 本机三轮中位数中，20 MiB 附件组装、压缩入库并读取时的分配量从约 223 MiB 降至 2.9 MiB，耗时 126 ms 与 125 ms。15 MiB IMAP 附件解码基准从约 101 MiB 降至 13 KiB，耗时从 52 ms 降至 35 ms。
- 合成 IMAP 三批 75 封的首批事件在 136–178 ms 出现，整轮在 345–556 ms 完成。发件测试保持首个邮箱阻塞，第二个邮箱的即时任务在入队后 8–17 ms 进入模拟传输，并在慢任务释放前接续处理定时邮件。以上数字来自本地样本，连网耗时会随服务商和网络条件变化。

## 历史邮件与日常操作

在 `desktop/` 下执行下列基准。它会在临时 SQLite 库中写入 20 万封短正文、10 万个会话及全文索引，按 50 封一页检查收件箱、历史翻页、账户筛选、全文、两字中文检索、单封详情和目录计数。邮件大小列为模拟值，容量验证须另用真实文件导入。计时范围是本地数据库调用。

```powershell
go test ./internal/search -run '^$' -bench '^BenchmarkMailHistory$' -benchtime=7x -count=1 -benchmem
```

- 用合成邮件检查智能归类的预览、开关、歧义、历史回溯、规则优先级及镜像重试。对比清理附件缓存前后的原件与恢复文件，检查引用同一文件的多条记录。
- 检查两张以上正文内嵌图自动适应，批量缩放后撤销一次并检查签名、引用与发信 MIME。验证提醒改期、撤销、重复领取、转发、发送失败和回复后移动文件夹。
- 自动化测试覆盖旧库升级、条件分组及排除、实际规则命中、增量入库和历史补拉、去重与批次隔离、到期复核、发送检查、事务回滚、独立会话及外部授权。结合[事件目录](../product/AUTOMATION.md)，用合成数据核对规则关联、搜索预览、手动运行及深浅主题。真实投递、模型调用与系统通知需另行验收。
- 用 `go test ./internal/automation ./internal/mcpserver ./services -run 'TestAssistant|TestOmniAutomation|TestAutomationAssistant'` 及前端 `pnpm exec vitest run spec/automation-assistant.spec.tsx spec/automation-workflow.spec.tsx spec/mcp-access.spec.tsx` 验证助手查询、新建、局部修改、重复提交、冲突、放弃建议和权限范围。侧栏和后台 MCP 目录分别包含 43 和 28 个工具。编辑完成后核对原编号、启停状态与运行历史。

## Omni AI 内置智能体

在 `desktop/` 运行 `go test ./internal/ai ./internal/omniagent ./internal/search ./internal/automation ./services -run 'TestAgent|TestOmni|TestAutomat|TestSemantic|TestChat|TestToolContext|TestMatchMailIDs|TestMemoryScope|TestExplicitMailRefs|TestPartialSubjectRefs|TestRecentFocusCapsBroadAutoCitation|TestRecentFocusGroupFollowup|TestCallKey|TestConflictingMailTargetGuard|TestReadSelectedRejectsSRefWithHint|TestCallFeedbackUsesDeclaredTools|TestConsecutiveInvalidCallsStopWithoutProgress|TestLocalMailboxRejectsCursorDirectionChange|TestReadOnlyContinuationPrompt|TestSanitizeHistoryAddresses|TestRedactHistoryAddressTokens'`。涉及并发执行、停止、审批或工作空间切换时加做 `go test -race ./internal/ai ./internal/omniagent ./internal/search ./internal/mcpserver ./internal/outbox ./services -run 'TestOmni|TestAutomationsStopAndLock|TestAgentStream|TestAgentToolTrace|TestChatStreaming|TestToolContext|TestNativeAgentProtocols|TestClassifySensitiveMail|TestMatchMailIDs' -count=1`。在 `desktop/frontend/` 运行 `pnpm exec vitest run spec/omni-agent.spec.tsx spec/omni-stream.spec.tsx spec/omni-history.spec.tsx spec/omni-approval-modes.spec.tsx spec/omni-session-lifetime.spec.tsx spec/agent-desktop-companion.spec.tsx` 验证侧栏和协作窗。

- `TestOmniToolSchemas`、`TestOmniADKLongRun` 和 `TestOmniLegacySearchCheckpoint` 检查 Eino 工具必填项、长任务回填、旧版等待记录与原片段摘要的兼容性。
- `TestOmniToolArgumentRecovery`、`TestCallFeedbackUsesDeclaredTools` 和 `TestOmniInvalidArgumentsStopWithoutProgress` 覆盖声明驱动纠错、清除无效原参数及连续失败停止。`TestConsecutiveInvalidCallsStopWithoutProgress` 验证有效调用重置停止条件。`TestOmniMailboxOldestPaging` 和 `TestLocalMailboxRejectsCursorDirectionChange` 核对最早优先、同毫秒邮件续页及方向校验。`spec/omni-tool-recovery.spec.tsx` 检查具体工具、行内原因、用户拒绝和旧记录兼容。
- `TestOmniMailboxBatchKeywords`、`TestOmniMailboxSubjects` 和 `TestOmniMailboxSubjectPages` 覆盖批量词、字段交集、联系人别名、跨邮箱、权限与长主题续页。`TestOmniMailboxReuse` 和 `TestOmniMailboxReadReuse` 核对交替重复检索、等价条件复用和正文偏移。
- `TestOmniFollowupMailJump`、`TestOmniMailChoice`、`TestOmniAmbiguousPriorSubject` 覆盖话题切换、同名邮件、编号变化、用户改口、跳过、资料失效和跨轮澄清。`spec/omni-history.spec.tsx` 检查等待输入时的资料清单和提问卡。
- `TestOmniNavigateSearchResult`、`TestMailNavigationRejectsUnavailableTargets` 和 `TestMailNavigationNeedsReaderConfirmation` 覆盖检索编号定位原信、授权范围、错误回执及未确认时的结果。`spec/agent-mail-navigation.spec.tsx` 覆盖列表外邮件、筛选重置、刷新后选中、切换工作空间和并发跳转。
- `TestOmniTimeoutContinue` 和 `TestOmniTimeoutAfterWrite` 核对分段执行、提交去重和已保存草稿。`TestOmniSearchFollowup` 覆盖自动承接最近任务、显式选择、旧版超时误读和撤权。`TestOmniConversationMemoryAcrossScopes` 核对切换选中邮件和确认模式后会话记忆仍连续，`TestOmniTemporaryRunExcludedFromMemory` 与 `TestOmniKnowledgeScopeContinuesAndInvalidates` 核对临时授权排除和资料库版本隔离。`TestOmniSearchInquiryPages` 与 `TestOmniSearchRelatedConsent` 覆盖历史检索、询盘相关词、相同时间的跨轮分页及授权范围。`TestOmniSearchDynamicVariants` 验证物流、售后、多语言短语及字面检索。`TestOmniSearchStopsAlternatingQueries` 验证交替重复查询的停止条件。侧栏输入续接见 `spec/omni-lock.spec.tsx`。
- `TestOmniCitedMailFollowup`、`TestOmniMailChoice` 和 `TestOmniContinueEarlierQuestion` 核对自动引用优先级、明确换信、多封候选本地澄清、主题找回、撤权和旧记录连续续接。`TestOmniPartialSubjectFocus`、`TestOmniPartialSubjectGroupStaysMultiple`、`TestOmniBroadAutoFocusCleared`、`TestPartialSubjectRefs`、`TestRecentFocusCapsBroadAutoCitation`、`TestRecentFocusGroupFollowup`、`TestCallKey`、`TestConflictingMailTargetGuard`、`TestReadSelectedRejectsSRefWithHint`、`TestReadOnlyContinuationPrompt`、`TestSanitizeHistoryAddresses` 和 `TestRedactHistoryAddressTokens` 检查主题片段唯一/多封聚焦、整组追问保留候选、泛词不误命中、空白焦点不堆入候选、写入/读取/往来与跳转引用归一、工具默认值与等价时间归一、只读续接提示和历史地址脱敏（含记忆规划与摘录）。`TestOmniSentFolderAnswer`、`TestOmniReadAnswerReview` 和 `TestOmniStalledReadSummary` 检查文件夹名、未核实的写入声明、逐次授权和只读收尾，确认复核期间工具无法执行。
- `TestAgentEffortPayload`、`TestOmniEffortSelection`、`TestOmniLiveToolProgress` 和 `TestOmniTimeoutContinue` 覆盖各渠道请求、无效档位、重复提交、公开进度和超时续接。`TestModelEffortMetadata`、`TestModelRefresh` 和 `TestOmniModelRefresh` 检查自定义档位、默认值、缓存隔离和刷新失效。侧栏用 `spec/omni-thinking.spec.tsx` 检查档位顺序、刷新后的默认行为、强度选择、步骤展开和计时退出。
- `TestOmniApprovalModes` 对照内置会话目录验证两档模型工具。`TestOmniWorkspace` 覆盖手动恢复、共享字段、过期缓存、撤权、草稿编辑、并发限额、发件入队和撤销。`TestOmniSendChangesRequireNewApproval` 修改待确认草稿后复验审批。`TestOmniWorkspaceConcurrentSendLimit` 清空审计后并发争用最后一个名额。`TestOmniExpireAfterWrite` 检查审批过期后仍能查看先前的写入回执。前端检查切换会话、新建、锁定、队列、运行中切换和其他引擎的请求字段。
- `TestOmniMessageAction`、`TestOmniWorkspaceDraftPrefillFailure` 和 `TestOmniWorkspaceCalendar` 用合成数据检查批量整理失败回滚、禁读保护、完整草稿写入、日程修改与删除后的版本核验。`TestOmniWorkspaceEscapedMailPaging` 按返回位置拼回长邮件，核对含引号、换行和特殊字符的正文。`TestOmniWorkspaceMailboxFilters` 与 `TestOmniWorkspaceMailboxPaging` 核对未建索引的邮件、组合筛选、特殊字符及任务内翻页。
- `TestOmniSearchLatestShared` 等检索用例用本地模型回放和合成邮件验证工作空间搜索、同一封邮件复用引用、摘要回退、跨字段匹配、中英文连写、中文短词、字面通配符、最新五封可共享邮件、审批前暂停、跨邮箱歧义、检索入口间复用跳过决定、同批跳过、检索时间固定、毫秒边界、邮箱变化后重新授权、撤权和临时授权的记忆隔离。
- `TestOmniSearchReplyPreview` 核对检索原信、确认卡、回复收件人、保存重试、撤权和发件审批。`TestOmniWorkspaceThreadTargetChanged` 模拟两个邮箱共用往来编号，验证重新确认前没有读取新目标。
- `TestAgentStream` 和 `TestOmniStream` 回放三种流协议、交错工具参数和断流。用本地 HTTP 服务暂停响应，检查首段已推送、刷新能恢复预览、临时文字未写入历史。验证服务返回完整 JSON 时的兼容性、停止、迟到分片和工具完成后的正文显示。检查原邮件移入回收站、禁止读取或更新高风险标记后，刷新和后续分片均受当前权限约束。用合成工具回合核对协议续接信息只回填给原服务，界面、历史和检查点均不含这些信息。
- `TestOmniHistoryPages` 核对同毫秒写入的记录顺序、跨会话游标校验、预览恢复、重复提交和完整历史。前端回放向前翻页期间收到新分片和清空记忆的事件，检查旧消息顺序、操作卡失效与失败后重试。
- `TestOmniStreamUnrelatedErrorsAreNotRetried` 验证无关的参数错误只请求一次。`TestOmniStreamFallbackRetainsTools` 验证只在普通模式支持工具的服务。`TestOmniStreamLockAndResume`、`TestOmniRecoveredStepRejectsOldEvents` 和 `pnpm exec vitest run spec/omni-lock.spec.tsx spec/omni-session-lifetime.spec.tsx` 检查锁定后清除临时内容及手动继续。复验时延迟返回锁定前的历史页、停止结果和提交结果，检查解锁后仍能看到新回复。
- `TestRunCommandAllowsAdvancedModeIncludingBackground`、`TestOmniRunCommandNeedsAdvancedPermission`、`TestOmniRunCommandAlwaysConfirmsEvenAuto`、`TestOmniRunCommandDenied`、`TestOmniAutomationRunCommandConfirmsAndExecutes`、`TestOmniUploadTextAndImage`、`TestOmniUploadImagePayloadAndInvalidFile` 和 `TestOmniUploadModifiedAfterStageRejected` 覆盖默认开启与权限开关、前台与自动化逐次确认、拒绝、命令执行、上传文本/图片、多模态请求体、文件变更校验以及 Omni 用户消息附件持久化。`TestAgentTurnAttachmentsMigration` 与 `TestActivityAndArchiveSurviveRestart` 覆盖 v51 `attachments_json` 迁移、用户轮次附件持久化和分支会话复制。`TestShellGuideCoversPlatformAndLimits`、`TestCommandToolDescriptionAndPermissionDetail`、`TestCommandEnvDefaultsPreserveInherited`、`TestRunCommandUTF8Output` 和 `TestRunCommandExitCodePreserved` 覆盖平台 shell 与限制指引、审批详情中的 shell 与非交互说明、默认环境变量保留已有配置、UTF-8 中文输出及退出码保留。`TestAdvancedPermissionsDefaultAndMigration` 覆盖默认开启、旧配置一次性迁移与迁移后手动关闭保留。`TestUploadImageStreamServesValidatedImageOnly` 覆盖 `/omnimail-upload/<id>` 仅返回图片、校验 ID/大小/版本哈希并拒绝非图片与篡改文件，TIFF 转为浏览器格式。`TestAdvancedPermissionArgsAndPolicy`、`TestCommandPermissionRequiresAdvancedAndPerCommand`、`TestImageInputBuilders`、`TestCodexTurnImageFilesAreTemporary`、`TestCodexApprovalRequestUsesPerCommandPolicy`、`TestCLIAgentTurnPreparesUploadsAndAdvancedPermissions`、`TestCLIAgentAutomationUsesAdvancedPermissions`、`TestPerCommandPermissionDoesNotCacheSessionGrant` 和 `TestCodexAutomationCommandsConfirmOneByOne` 覆盖命令行智能体的共享上传限制、各协议图片内容、Codex 高级权限参数与审批、后台自动化逐条命令确认、等待状态通知以及不缓存会话授权。前端另跑 `pnpm exec vitest run src/components/ai/omni/OmniUploadButton.test.tsx src/components/ai/AgentUploadImageThumbs.test.tsx src/components/ai/AgentTurnAttachments.test.tsx src/components/ai/useAgentComposerDrop.test.tsx src/components/settings/AiSettingsTab.agent.test.tsx spec/agent-permission-approval.spec.tsx`，核对文件与图片按钮、缩略图灯箱与移除、消息气泡附件展示与灯箱、拖入暂存与高亮、默认开启可关闭以及权限审批界面。
- `TestChatStreamingRevokeStopsOutput` 检查单封问答和正文分析的中途撤权。`TestOmniAttachmentPinnedBeforeConsent`、`TestOmniReapplyForSend` 和 `TestOmniForgetSelectedMailWithoutChat` 覆盖附件替换、过期和拒绝后重新申请、清空派生记忆。前端另跑 `pnpm exec vitest run spec/agent-connection.spec.tsx spec/omni-approval-retry.spec.tsx spec/mcp-settings.spec.tsx` 核对输入与技能、审批入口、中英文说明及 MCP 设置。
- 使用临时工作空间、合成邮件、本机日程和可控模型响应。检查两封邮件改期、确认与跳过、引用编号、受限工具、真实发件箱状态、重复提交、工作空间隔离和授权过期。模拟中途退出、迟到结果、改稿、删除会话及清空问答。发送用例只验证本地队列和撤销。
- `go test ./internal/ai -run TestAgentRecall -count=1 -v` 对 100、1,000 和 10,000 轮分别测 100 个有标准答案的样例。检查候选覆盖、前三命中、误引和更正。多主题用例交叉组合项目名和事项，只回放双语短语，另有原文无字面重叠和无关问题。结果衡量固定回放下的检索，实际模型的语义理解和翻译需要另测。
- 手工验收使用测试账号，逐项检查模型工具探测、原生回填、流式中断、侧栏和协作窗的窄窗、键盘、中英文与光暗主题。核对设置的共享范围与实际请求。测试投递时以发件箱和收件端回执为准。

## Codex 与快速接入验证

- 用多个常规邮箱核对快速接入的搜索多选、全选当前邮箱和包含新增邮箱的授权。确认默认 7 项权限对应 17 个接口，全部常规邮箱可选择 16 项权限和 37 个接口。检查切回指定邮箱、关闭正文、恢复常用权限时的联动以及失败重试复用已签发密钥。

常规验证使用仓库根目录的 `task verify`。以下可选集成测试在 `desktop/` 运行，使用临时配置与本地测试数据。第一项需要 Codex CLI，第二项需要 Windows、Codex CLI 与 Claude Code CLI。

```powershell
$env:OMNIMAIL_TEST_CODEX_RPC = '1'
go test ./internal/agentharness -run '^TestCodexIsolatedLocalProvider$' -count=1
$env:OMNIMAIL_TEST_PLUGIN_CLI = '1'
go test ./internal/mcpbridge -run '^TestIsolatedPluginCLI$' -count=1
```

- 通过本地 Responses 模拟服务检查两轮会话、原生技能正文、推理强度、工具状态、用量、历史、技能开关、分支和归档恢复。
- 使用独立的临时目录安装并重复导入插件，验证 Codex 工具发现、Claude Code 连接、邮箱授权、端口变化与撤销。
- 在「MCP 与 API」分别通过快速接入、创建 MCP 密钥、创建 API 密钥验证授权。核对附件与正文联动、API 只读、显式授权邮箱、端口上下限和两种地址。快速切换调用记录筛选，确认旧结果不会覆盖新选择。检查取消清空与撤销授权。
- 在「外部客户端」对照密钥和可授权目录，检查受控直发额度、验证码原文、全邮箱要求、预填表单的草稿依赖及三条 HTTP GET 路径。在「内置智能体」分别搜索侧栏和自动化工具，核对后台限制及逐封审批。
- 浏览器以中英文、明暗主题覆盖技能菜单、推理强度、执行计划、追问、排队与接入面板。另检查窄视口下的停止按钮和审批入口。保留一条模拟的外部发信审批，在不同侧栏宽度下切换「手动确认」和「全自动」，检查模式按钮和审批卡均可操作，原请求仍待审批。

## 桌面窗口手工冒烟

- 在 Windows 触屏设备上用手指滚动列表，停稳后点时间旁的「更多」和标签子菜单。检查滚动是否误选或拖动邮件，切换到鼠标后检查右键、悬停、拖放和最大化按钮的贴靠浮层。用键盘检查焦点提示和 Esc 关闭菜单。
- 在 960×640、1280×720 和 1440×900 分别查看中英文收件箱。检查批量命令、会议时间与工具栏的边界，点对话气泡查看操作，滑动收件人候选列表后再点选，确认只添加一次。

涉及原生窗口、系统托盘、本地空间切换或 WebView2 动效时，可执行 `task dev`（或 `task build` 后运行 `task run`）核验冷启动开屏、三断点响应式布局、亮/暗主题扩散切换与 4 步连接探测握手反馈。

- 将主窗移离屏幕原点后最大化，通过托盘菜单「退出」结束进程再正常启动。主窗应完整覆盖原显示器工作区，不需最小化恢复；当次冷启动应播放一次开屏。
- 关闭主窗使其隐藏至托盘，再点击托盘图标恢复。已有主窗应直接显示，不重播开屏。用 `--silent-tray` 启动时也不应自动显示主窗或播放开屏。
- 在「设置 → 隐私」关闭默认拦截后查看带远程图片的普通邮件，不应显示拦截提示；重新开启则仍可单封放行。`dmarc=pass` 且 `dkim=pass` 的正常转发邮件不应误报；高危（`danger`）与轻度提醒（`warning`）邮件应分别按红/琥珀三段式横幅渲染，`SPF/DKIM/DMARC` 三枚胶囊按真实结果分色，高风险邮件仍强制拦截外链图片，点击「信任此发件人」可收起当前会话横幅。
- 在已有其他账户后台同步时新增邮箱，弹窗应只显示新邮箱的进度。计数未知时只显示阶段；空收件箱不应显示虚构的 `1 / 1`，同步失败也不应显示完成。
- 打开一封邮件，在宽屏（≥ 1440 CSS 像素）通过顶栏和 `Ctrl+J` / `Cmd+J` 连续切换首选智能体侧栏。侧栏应整块左右滑动，中途反向应从当前位置折返，阅读区宽度跟随且结束时不跳变。缩到窄屏后侧栏改为浮层，阅读区宽度不变；确认可通过遮罩、关闭按钮或 `Esc` 收起。启用系统「减少动效」后，开关应直接切换。
- 展开、收起和拖动智能体侧栏，在 430–600px 阅读区检查常用邮件操作保持单行，低频操作收进「更多」。主题下方的工具区独立布局。摘要、拟回复和更多分析在原位切换，已输入回复时插入草稿应保留原文。
- 点击「拟回复」应先展示可选方向。留空生成后，改方向再生成、换语气并切换邮件。核对确认框中的方向与个性化记忆，检查当前工作空间的偏好可以保存、清空和重启恢复。
- 用本地模拟模型连续问答 30 轮以上，早期写入一项交期及后续更正。重启后输入相关问题，打开「记忆」核对近期对话、早期要点和相关原文，翻页核对原始记录。更改共享字段、记忆或关闭历史共享，核对预览与模型请求。清空前取消一次，再确认清空，仅本封问答和归档应被清理。
- 使用无共同关键词的跨语言追问核对语义检索。预览仅查本机，发送后检查增量总结、编号校验、长回答中段和末尾的相关原文与重启后的来源展示。让整理请求返回无效 JSON、取消请求或在整理期间撤销共享，分别核对本机回退、取消后无写入和撤销后停止生成。
- 使用千轮合成记录检查候选外召回、整理输入上限和回答历史上限。跨批次更正一项决定，核对轮次和旧说法的替换，验证否定条件完整、助手建议与伪造引文无法写成用户原话。用相同请求编号重试，核对只保存一轮。生成时收紧共享范围，检查结果未落库。取消后立即清空，确认旧回答不会重现。
- 在亮、暗主题及收件箱、归档等视图下，使用默认免费翻译，在关闭 AI 且无 API Key 时，对含表格、图片和代码块的外文邮件确认翻译。检查「翻译」位于正文工具条内，浮层可随按钮定位和关闭；工具栏、横幅、气泡不显示品牌。切换原文、仅译文、双语及主题开关，核对图片策略与智能体侧栏未受影响。
- 在「设置 → 邮件翻译」保存自定义 HTTP(S) 端点、修改超时并执行连通性测试（仅发送固定样例），再恢复默认端点。切到 BYOK 后验证需要启用并配置 AI，并用同一封邮件及相同语言选项检查不复用旧引擎译文。关闭翻译总开关后，两条路径都不能再触发翻译。默认和 BYOK 路径都不应向上游转发敏感邮件。
- 使用本地模拟翻译端点控制第二批返回：首帧显示 `0 / N`，等待期间首批正文和可选主题可读。中途切换显示模式、停止或令第二批失败；重启后核对断点，再继续时首批不得重发。完整命中时无引擎请求、无入场动画，重新翻译才从零开始。滚动到正文中部，检查增量不重置位置、不重载图片；亮暗主题和系统减少动态效果下分别检查横幅及正文。
- 在本地测试工作空间导入同名而包含 8 或 50 个长邮箱地址的联系人。亮、暗模式与窄窗口下，确认工具栏不换行、44px 提示条只显示组名与数量。关闭提示后仍可用「整理重复项」打开审阅；每组默认两行，展开后仅组内滚动。更换主邮箱、排除一个地址，核对底部精简数与确认文案；合并后查看备用邮箱、VIP 与往来历史，确认排除项仍单独存在。
- 拖动智能体侧栏左缘的分隔线，再用方向键和 `Home`/`End` 调整；检查宽屏阅读区不会被挤没、窄屏浮层不挤压阅读区，且重新启动后恢复首选宽度。使用「问 Omni」或 `Alt+A` 打开浮窗，检查空白问答框的多行输入、长对话滚动、`Esc` 最小化和恢复输入。选择「转到侧栏」，核对邮件和未发送的问题。检查「@ 当前邮件」的自动引用、取消与恢复，以及「含问答」在移除、发送和更换邮件后的状态。提问检查 Markdown 加粗、列表、代码和长词换行；切换邮件、重启后检查原邮件仍可恢复已完成问答。在「共享与隐私」逐项更改姓名、主题、发送时间和优先级，在「偏好与记忆」切换问答记忆，重启及切空间核对选择。核对正文区、问答和日程提取确认框，缩小范围后历史仅使用匹配项。
- 对一封普通邮件只执行「总结当前邮件」，确认摘要区生成结果、拟稿仍未生成，邮件卡片立即显示「AI 已摘要」。切换文件夹、刷新列表、重启应用后标记仍应存在；只拟稿、只提问、只翻译或摘要失败时不应出现此标记。对外文邮件切换拟稿语言、生成草稿并换个语气，确认摘要未改动；点摘要区刷新只更新摘要。 从正文工具条选择提炼待办，检查分析结果在正文中显示，问答历史独立。
- 默认关闭自动摘要时打开普通邮件，确认不发送模型请求。开启后保持正文摘要展开，快速切过多封未摘要邮件，确认停留 300ms 前不发起请求，离开时取消；再次打开已摘要邮件复用 SQLite。用真实邮件验证时，另检查验证码等敏感邮件静默跳过，收起摘要与后台同步不会触发，手动拟稿、追问和刷新仍按设置确认。
- 选中一个有多封未读邮件的账户并进入「未读」。停留数秒，确认首封自动预览不会标为已读。单击一封邮件或通过上一封/下一封打开，只取消该封的未读样式并更新计数，不移除列表项；切换筛选再回来或手动刷新后，已读项才从未读清单清除。
- 邮件列表滚动超过 240px、正文阅读区滚动超过 320px 时，检查底部回顶胶囊（阅读区锚定在快速回复框正上方）、48px 渐隐及顶栏阴影；亮暗主题下点击胶囊、手动回顶、展开/收起快速回复框或切换账户/文件夹/筛选/邮件后，确认胶囊收起且底部落款与附件不被遮挡，打印时不显示胶囊。深滚动时同步当前视图和其他视图的新邮件，确保只统计当前视图、同一封不重复计数，不跳动；返回顶部后加载并清零。开启「减少动效」时应立即回顶。
- 在 Windows 桌面版的「通知权限引导」中发送测试通知。开启系统通知且关闭勿扰时，确认任务栏附近出现 OmniMail 通知；只出现「已提交给 Windows」但无横幅时，同时检查 Windows 通知中心。系统关闭通知时，测试应说明未发送；不论结果如何，应用内新邮件通知开关不应改变。
- 在亮色、暗色以及窄屏抽屉中查看「我的邮箱」，用长短账号名和 `0`、`8`、`19`、`128` 未读数确认状态点和数字右对齐，且点击仍能切换筛选。
- 搜索「记忆」「共享」「验证码」「端口」「调用记录」后进入匹配分区。检查方向键与 `Home`、`End` 切换，分区切换后保留草稿，切换工作空间后不沿用。检查中英文、窄窗口和深浅主题。
- 首次进入 AI 助手，核对模型默认值不会触发未保存提示。更换密钥后重新获取模型，测试连接后仍需保存。
- 在「设置 → AI 助手 → 模型与密钥」选 DeepSeek 等官方服务，确认没有 Base URL 输入，填入自己的密钥后获取模型，检查搜索选择和留空复用已保存密钥；切换提供方不应沿用上一家模型或临时密钥。自定义端点不支持 `/models` 时仍可手填并保存，测试连通性不应提前保存；同样检查免密 Ollama 与带密钥的内网 HTTP / 公网 HTTPS 自定义网关。
- 在亮色、暗色下分别检查工作台三栏、AI 抽屉、写信、设置和长下拉列表。短内容不出现遮罩；底部还有内容时显示渐变，滚到底后最后一行不被遮挡。拖动窗口或加载更多邮件后确认渐变自动更新，滚轮、触控板、方向键、底部点击和选中文本仍能使用；阅读区切换邮件回到顶部。PDF 附件的内嵌原生查看器不受应用 CSS 控制。
- 在 960、1024、1025、1200、1201、1280、1281、1680、1681 像素宽度下显示导入进度和更新提示。宽度超过 1024 像素时加上日程倒计时。切换多账号手动同步、完成和需要授权状态，在中英文下检查搜索框、清空按钮、进度、倒计时和窗口控件的点击区域。
- 从工作空间菜单和 `Ctrl+,` 打开设置。检查 `Tab` 和 `Shift+Tab` 在弹窗内循环，`Esc` 后焦点返回原入口。选择主题或圆角后通过侧栏或系统托盘立即切换空间并返回，检查原空间的外观和保存失败重试。锁定后解锁，检查旧会话保存失败时能否继续切换。在另一空间中改变系统主题，切回跟随系统的空间确认外观。
- 在首次引导页和「工作空间菜单 → 设置 → 通用 → 界面语言」切换 `简体中文 ↔ English`，确认 `:root[lang="en-US"]` 同步生效且重启后保持；亮/暗主题及 1728px 与窄窗口宽度下，核对列表 `All / Unread / Starred / Files` 分段 Tab、读信工具栏、AI 卡片头部芯片、快速回复发件锁均单行无溢出，检查设置左侧四组导航和底部关于入口的图标与文字完整，右侧各组标题可见，设置项使用纯文字，读信主界面显示中性 `Built-in free engine` 而设置页显示 `Bilibili Free Translate (Recommended)`，且全部品牌与操作图标保持一致。

### macOS 外观与视图切换

- 在 macOS 上启动后，窗口应显示系统原生红绿灯（左侧、垂直居中），前端不再绘制最小化/最大化/关闭按钮；顶栏文字与搜索框不被红绿灯遮挡，标题栏空白区可拖动窗口、双击由系统处理最大化。
- Dock 中的 OmniMail 图标与相邻系统应用尺寸观感一致（1024 画布内 824 内容留白），不出现「撑满圆角块」的偏大效果。
- 窗口统一使用「原生标题栏 + 不透明页面」：任何系统版本下页面底色都应保持不透明，不得出现发灰或透出桌面背景的异常；页面任意区域截图放大 2 倍后文字边缘应锐利，无位图重采样造成的虚边。
- 在收件箱 / 联系人 / Muse / WorkBuddy 之间来回切换，旧视图应在约 120ms 内淡出、新视图在约 320ms 内轻滑淡入，两层有交叉过渡，不得出现内容瞬间硬切或空白闪烁；开启「减弱动态效果」（系统设置 → 辅助功能 → 显示）后只保留 100ms 纯淡入淡出。
- 点击左侧导航项与邮件卡片时，高亮变化应为 150ms 过渡而非瞬跳。
- 在 macOS 与 Windows 上分别验证系统级未读角标与浅/深色图标自适应：新邮件同步到达、单封标已读/未读、全部标为已读与撤销、归档/删除、切换空间时，macOS Dock 应实时显示精确收件箱未读数，Windows 任务栏覆盖角标应显示 1~99 或 99+ 且系统托盘叠加未读红点与悬停计数；未读归零或空间进入 PIN 锁屏时角标与红点立即清除；切换系统浅色/深色外观时，macOS Dock/菜单栏与 Windows 托盘/未固定窗口图标实时切换对应深浅色图稿且未读角标不丢失。

## 工作台回归检查

- 进入通用设置，切换界面语言、外观和三档圆角。在设置侧栏选择「收件箱与阅读」，切换垃圾邮件和回收站位置，核对常规侧栏、折叠栏和抽屉。
- 用本机图片核对延迟悬停、移开、点击打开灯箱、键盘切图与 Esc 退出。未缓存的远程附件在点击后才下载。
- 在待办中创建事项，切换日期、筛选和搜索，进入日历确认选中项，在两种视图之间完成和恢复。验证同 UID 多邮箱、跨周和全天日程。
