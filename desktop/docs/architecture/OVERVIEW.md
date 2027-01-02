# 架构概览

### 写信选人和通讯录同步

每个工作空间可绑定一个 IMAP 邮箱。工作空间打开后，后台检查 SQLite 变更标记，定期拉取 `OmniMail Contact Sync` 目录中的加密增量。读完后按字段和集合合并，事务保存基线、游标和待确认批次，再追加到邮箱。工作空间关闭时取消请求。详见[通讯录同步协议](../decisions/ADR-008-contact-sync.md)。

写信选人窗口按工作空间载入本机联系人和分组，按发件邮箱匹配企业目录，确认时复核草稿、收件栏和备用地址。用户主动备份时，`ContactService` 校验空间和 IMAP 邮箱，`internal/contacts/backup` 在事务中读取联系人和分组，使用独立密码、随机盐和 Argon2id 派生密钥，以 AES-256-GCM 加密。明文上限 8 MiB。同步器复用账户代理、登录及文件夹操作互斥，通过 APPEND 写入专用目录。恢复按 UIDVALIDITY 与 UID 定位，用 BODY.PEEK 读取，经过解密和内容校验后在单个事务中合并。详见[使用说明](../development/ENTERPRISE_DIRECTORY.md)。

### 企业通讯录

263 企业目录只通过 263EA 账号协议读取。打开或解锁工作空间、添加或更新邮箱、每五分钟检查以及手动刷新时，`ContactService` 读取该邮箱在凭据库中的密码，`internal/contacts/enterprise` 按账户代理路由连接 `ea.263.net:443`，以 AES-128-ECB 加密口令完成 `263EAP` 登录、取长度和下载，解压校验 MD5 后把 GB18030 目录 XML 转为 UTF-8 解析。目录超过一小时自动更新，手动刷新跳过间隔，失败保留原名单并退避重试。

打开企业通讯录时，`internal/contacts/enterprise` 校验工作空间和邮箱，从 `enterprise_directory` 与 `enterprise_members` 读取缓存名单、版本与上次同步时间；缓存为空或过期时自动触发同步，刷新时复核已选成员、拦截状态和草稿已有地址。写入前校验邮箱身份、创建时间和目录版本后整表替换。写信联想按同一邮箱查询本机缓存。详见[企业通讯录](../development/ENTERPRISE_DIRECTORY.md)。

### 工作空间隔离与桌面体验

- 设置修改按工作空间合并，空闲 220 毫秒后串行写入。主题选择立即加入待保存内容，动画只负责显示。创建或切换空间前先写完原空间的修改，失败后保留修改供重试。托盘通过 `switch-profile` 事件发起切换，复用同一保存流程。后端要求 PIN 时，前端打开解锁弹窗。手动锁定优先执行，旧会话的失败请求不会阻塞下一次解锁。前端切换空间时取消旧主题过渡。`ProfileService.UpdateAppSettings(profileID, patch)` 与 `ProfileManager.UpdateAppSettingsForProfile` 在写入前核对活动空间和会话。
- 顶栏左端控制侧栏，右端保留更新、智能体和窗口控件。工作空间菜单提供设置入口，窄窗中同时提供更新入口。打开设置时焦点进入弹窗，关闭后返回入口。语言、主题和圆角由通用设置统一管理。工作空间入口采用按空间颜色着色的圆形首字标，管理列表按名称显示。正文、附件与对话图片共用简洁灯箱，缩放、平移和旋转直接作用于图片，外层负责切图与开合动画。切图时重置视口与重试状态，复制与保存使用原图。联系人列表与分组成员列表按固定行高窗口化渲染，支持滚动、跨窗口选择与全选。

### 通讯录分组、vCard 与备份同步

`internal/groupname` 与 `internal/contactval` 统一分组和邮箱校验：新输入严格校验（分组 1 至 80 字符、邮箱格式与长度、联系人字段无控制字符且限长），历史数据保留超长分组、异常邮箱、NUL 备注与超长字段，避免个别旧记录导致整本通讯录无法备份或同步；实际发信仍经 `mailproto` 严格收件人校验。SQLite v37 合并已执行 v25/v36 空间中的分组大小写别名并保留旧长分组、空组和成员关系；v38 将备用邮箱表重建为完整地址主键，恢复与同步按完整地址小写身份查找/更新/删除联系人和别名，避免 NUL 截断比较导致误合并或误删。vCard 导入限量 10 MiB 并逐卡校验，异常卡片跳过；导出仅在用户明确选择目标后写入且不受列表 500 人分页限制。备份与增量同步按 Unicode 大小写折叠匹配分组和成员增删，旧异常数据可完整往返且不会静默丢失成员关系。详见[企业通讯录](../development/ENTERPRISE_DIRECTORY.md)。

### 账户网络与代理

- SQLite v18 `account_proxies` 保存账户级 `custom`（专用代理）与 `off`（强制直连）覆盖项，代理密码独立加密存储于当前空间 `secrets.vault`（`account:<id>:proxy_pass`），无记录即继承工作空间，随账户删除级联清理。路由注册表采用无锁库外 I/O 与代际计数，修改账户策略时仅撤销并重连该账户（含全量历史同步与待发队列唤醒）；修改空间全局代理时仅重连继承策略的账户。
- 邮件协议、后台全量与联系人历史回填、附件下载、OAuth 令牌刷新及 Gmail/Graph/JMAP 发件共用按账户的 TCP/HTTP 选路；专用模式严格阻断回退、忽略系统绕过列表且禁用本机 MX/SRV 邮箱域名发现。放行邮件外链图片时，`RestoreRemoteImagesProxied` 将 `<img data-omnimail-src>`、`data-omnimail-bg` 与 CSS `omnimail-css-url` 统一改写至 `/omnimail-remote-image/`（保留空格/圆括号百分号编码且避免双重反转义错配），由后端校验邮件归属与公网目标（禁内网/回环 SSRF、直连多 IP 优先 IPv4 并顺序回退、标准浏览器请求头防 CDN/WAF 误拦截、按二进制魔数识别 PNG/JPEG/GIF/WebP/AVIF/BMP/ICO/TIFF、严格 XML 白名单审计静态 SVG 并强制 `sandbox` CSP、拦截脚本/事件/外部引用与 HTML 错误页、剥离敏感头）并经所属账户代理（明文 `http://` 走标准 HTTP 代理转发）流式返回。OAuth 本机回调、外部浏览器自身登录页、Muse Mail、WorkBuddy 与应用级 AI/更新器不属于账户邮件协议连接。
- OAuth 唤起外部浏览器前对专用代理执行握手与鉴权预检（未就绪立即阻断打开浏览器）；`FlowOptions` 分离普通 `login_hint` 与 Outlook 主邮箱兼容模式以保留 OIDC 身份声明，Outlook 备用 SMTP 节点探测复用同一代理上下文。
- 撤销倒计时使用发件箱的 `not_before_at`。立即发送按状态和截止时间原子提前原任务，调度器抢占后通过 `omnimail:outbox:progress` 推送发信阶段。SMTP 以 DATA 写入的 MIME 字节除以原始 MIME 大小，提交结束符后等待服务端最终回复。无法计量的通道只显示投递状态。
- 代理不可达或路由切换撤销连接且确认零字节送出时，`outbox_jobs` 保持退避重试且不消耗重试预算；已提交但未收到最终确认的邮件不自动重发。

### 收件箱文件夹与自动归类

SQLite v49 在各工作空间的 `sender_groups` 表中以邮箱和显示名称为联合主键。桌面邮件列表启用聚合时，`internal/search` 在当前检索条件下按收信时间和 ID 选取每组最新邮件，再应用分页游标，统计仍按实际邮件封数计算。打开聚合行时使用发件人名称和地址精确筛选，当前视图的已读操作和手动任务复用同一条件。

- 欢迎页和设置共用 `mail-import/clients`。`DiscoverMailClients` 通过 `internal/mailimport/clients` 探测已知客户端目录、本机配置指向的存储和系统选择器返回的位置。按账户、路径和客户端生成稳定来源标识。前端按当前空间的邮箱地址匹配目标，`StartClientMailImport` 在后台任务入队前校验工作空间、一次性预览标识、来源和目标。文件清单保留在 Go 端，打开时校验根目录、大小与修改时间。
- `mailimport.Manager` 串行调度每份来源，复用并行解析和批量写入，按目标邮箱检查 Message-ID 和原件指纹。未匹配地址按地址复用离线归档，未知身份按客户端和存储路径隔离，在写入事务中创建。同一目标邮箱先读原件，再处理邮箱大师的数据库副本和 Foxmail 7.2 的可读文字索引。按账户、有效记录和邮件编号核对正文、目录及附件。Foxmail 缺少自定义目录名时，限定同一来源地址和目标账户，至少三封不同邮件的 UID 和 Message-ID 均指向同一目录且无冲突，才复用邮箱大师或本机已同步的目录名。目录版本可用时同时校验 UIDVALIDITY。Apple Mail 按 MIME 部件编号恢复本机附件。切换工作空间取消当前队列并清除预览。
- Foxmail 7.2 先离线入库，再由 `syncer.ImportReader` 复用工作空间中同一地址、已连接的 IMAP 账户。只读选择文件夹，优先按 UIDVALIDITY、UID 和 Message-ID 读取信封，多个候选目录须唯一命中。缺少正文、附件或内嵌图片时也可在原目录按 Message-ID 查找唯一原件。仅恢复排版时要求精确定位。原位置失效后，可用发件人、时间和主题一致的另一份本机记录提供的位置重试。
- 通过 `BODY.PEEK` 取回原件，网络读取和 MIME 解析在写事务外完成。核对发件人、时间、主题、收件人、现有文字、附件和图片后，在同一事务中补齐内容、更新索引和关联线上位置，保留常规收信游标。本轮取回的原件也用于识别自定义目录。常规收信遇到同一目录内待补齐的导入邮件时，在大小限制内取回完整原件，避免大附件按需下载造成重复入库。
- Outlook PST 和 OST 通过 `internal/mailimport/outlook` 与支持 OST 的 `msilvoso/go-pst/v6` 只读遍历用户目录，按 MAPI 属性和传输头重建 MIME，递归读取邮件附件并共用容量限制。转换前计算稳定指纹，避免 MIME 分隔符变化或旧版邮件编号缺失造成重复。OST 按实际邮件建立目录和父级，跳过本机同步日志。PST 也保留自定义空目录。`mailfolders/importpath` 统一识别 IMAP、POP 和 Outlook 的常用目录，去除存档包装层。SQLite v55 将 v33 的 `pst_messages` 扩展为导入来源记录，关联内容指纹、批次、内容完整度和待确认目标。`pst_folders` 保存本机自定义目录，线上出现同一路径时复用或合并目录标识。
- `PreviewImportSync` 按当前账户、批次或自定义文件夹及其子目录读取待同步项，按 `LIST`、系统用途和分隔符匹配服务器目录。同步前再次核对会话、账户、连接目标、目录和邮件范围。保留原目录时，仅在确认后执行 `CREATE`，也可只同步已有目录。自选目标时，预览提供当前邮箱可用的目录及其能力，执行前按最新 `LIST` 重新解析目标或父级。新建仅接受单层名称。按邮件确认后更新本机位置，其他批次与未确认的邮件保留在原处。`APPEND` 前按目录查找邮件编号，唯一命中时用 `PEEK` 回读原件，写入后核对 UIDVALIDITY 和 UID。普通收信与反向同步按同一账户及已确认的目标目录核对原件指纹，指纹不同时再比对邮件编号、发件人、主题、发信时间、正文和附件内容。已知缺少附件时，完整原件须包含全部已保存的附件及新增附件。补齐内容、更新索引和关联线上邮件在同一事务内完成。上传中断后，对待确认的目录和邮件编号执行相同的内容核验，再恢复关联。[导入与同步语义](../product/OUTLOOK_PST.md#同步到邮箱)

- SQLite v28 在 `imap_folders` 记录 IMAP 目录层级分隔符、可选性、子目录能力、可用状态和发现时间。`internal/mailfolders` 将完整 `LIST` 结果映射到按账户区分的稳定标识。客户端内重命名保留标识，并按服务器实际目录迁移邮件及排队操作。
- `MailService` 复用账户连接和代理进行目录操作。移动时事务内复核账户和目标，更新位置并写入 `imap_op_queue`。优先使用 `UID MOVE`。基础 IMAP 在 `UID COPY` 确认后单独排队给源 UID 添加 `\Deleted`，支持 UIDPLUS 时再执行 `UID EXPUNGE`。同步跳过待删除原件，避免全目录清除影响其他邮件。
- 移动成功后按 COPYUID 重绑后续操作。缺失映射时，目标目录按邮件标识认领原记录，缺少 Message-ID 时使用原件指纹。源 UID 消失且目标已先同步时，按同一邮箱、目标、邮件标识和原件指纹核对副本。
- `internal/rules` 对增量来信使用显式移动规则。邮件、命中记录和队列同事务提交。手动运行与预览共用当前工作空间已同步收件箱的匹配逻辑，按账号作用域过滤。重试耗尽后回退位置并通过 `MailDelta` 更新列表和未读数。详见[操作与视觉规范](../product/INBOX_FOLDERS.md)。

- SQLite v29 的 `smart_filing` 按账户保存收发开关和发信启用时间。`internal/mailfolders.Match` 在本机对目录名、主题和去引用后的正文片段做 NFKC 归一化匹配。智能归类复用检索预览、IMAP 操作队列与冲突回退。本机发送镜像绑定服务器 UID 时与入队一起提交。

### 历史邮件、图片与未回复提醒

- `omnimail:sync:transfer` 按本轮任务、账户、文件夹及用途区分下载，跨批次累计 IMAP 正文分段实读字节（含重试流量）。每 500 毫秒按实际经过时间采样速度，每批对完整接收的 UID 去重计数。任务结束或取消时回收采样器并清除显示。
- IMAP 收信和历史回填先查询 `RFC822.SIZE`，每次下载按 45 秒加每 256 KiB 一秒估算，最长 3 分钟。单封超时后重连并核实 UID，使用其他邮件的正文作为连接对照。失败日志包含预计大小、已接收的正文分段字节数和实际耗时。
- SQLite v48 的 `imap_body_retries` 以文件夹、UIDVALIDITY 和 UID 为键。历史同步累计单封失败次数，普通同步沿用工作线程的连续失败计数。第三轮确认后先保存补拉任务再推进游标。每个账号每分钟检查一次，到期后用独立连接补拉一封，首次等待 5 分钟，失败后延长间隔。远端删除或补拉成功后清除任务，文件夹重建时清理旧代记录。`pendingBodies` 用于显示尚待补拉的数量。
- 达到 10 MiB 的邮件单独分批。根据 `BODYSTRUCTURE` 读取邮件头、各段 MIME 头、正文及内嵌资源，附件的 `remote_blob_id` 保存 `imap-part:` 和分段路径。服务端无法按段提供完整数据时回退到整封读取。查看源码和导出前补取原件，完整原件才写入原始邮件缓存。

- 文档预览共用附件下载和缓存。`/omnimail-preview/` 仅按当前空间和已缓存的附件 ID 读取，响应设置 `no-store`。PDF 由随应用分发的 PDF.js 在本机渲染，其他支持的格式由 `internal/documentread` 转成只读文本、表格和分页内容。ZIP 只列出文件清单，Office 内嵌图仅解析经过尺寸检查的包内 PNG 和 JPEG。预览文件上限为 48 MiB，解压体积上限为 96 MiB，非 PDF 内容最多展示 32 万字符、160 页或工作表、4 万个单元格，每张工作表最多 4000 行、100 列。

- SQLite v29 为列表增加按接收时间和邮件 ID 排序的复合索引。v31 的 `mail_folder_counts` 按账户、文件夹、未读和星标聚合，首次从存量邮件回填，以触发器同步增删和状态变化。导入按条数和正文大小分批写入，附件与原件保存在本地内容寻址存储中。旧邮件样式候选记入 `pending_html_repairs`，打开原信时读取对应原件。读取失败时保留标记。
- 附件缓存按文件哈希去重。配额清理和手动清理共用同一条路径，保护内嵌图、草稿引用和无法再次获取的附件。缓存配额为零表示不限。可在「设置 → 存储与数据」查看工作空间的实际占用。
- 阅读器限制图片可视宽度。写信编辑器通过单次事务批量调整本地正文图，保留引用、签名和图片源文件。构建 MIME 时只为宽于 640 像素且无指定宽度的正文内嵌图补充兼容宽度。
- 本地签名图通过 `POST /omnimail-signature-image` 将原始文件提交给当前工作空间。后端核对工作空间、10 MiB 大小上限、4000 万像素上限和实际解码结果。原图存入附件 CAS，`draft_inline_images` 使用空 `draft_id` 和 `simg-` 前缀记录共享引用。签名 HTML 只保存 `/omnimail-cid/` 路径，组装 MIME 时转为 CID 内嵌图。孤儿清理保留一天内的新上传以及账户签名、草稿和本地发件副本引用的图片。
- SQLite v29 的 `reply_reminders` 以原信为键，按本机日历日存储到期时间。发送成功的回复和同账户已发副本的精确回复关系写入 `answered_messages` 并清除提醒。系统通知和应用内提示分别通过 `notified_at` 和 `shown_at` 去重。工作台先订阅事件再加载列表，即使后台在启动时已处理到期项，首次加载仍能领取应用内提示。

### 收发与后台调度

- 普通 IMAP 同步按最多 25 封和已知大小 20 MiB 拆批。小范围增量可一次取回 UID 和大小，缺号或数据不全时回退发现流程。首批入库后立即发布新增 ID 和目录计数，后续批次按刷新窗口合并，收尾时发布剩余变更。
- 普通后台收件最多并发三个账户。第四个槽位供已经初始化的收件箱处理 IMAP IDLE，已排队的常规同步随后继续。同一账户仍只运行一个普通同步循环。大附件打开时按 MIME 分段读取，边解码边写缓存，确认完整响应和原邮件位置后标记可用。
- 发件调度每个工作空间最多同时投递三个账户。同一账户按到期时间串行，其他账户可以继续处理即时邮件和新到期任务。数据库原子认领保留撤销与改期语义，关闭空间时等待投递状态写回。顶栏按任务记录 SMTP 上传字节与服务器确认状态。
- 附件从磁盘流式编码为 MIME 并直接压缩到内容寻址存储，复制过程中复核 50 MiB 总附件上限。SMTP 从持久原件顺序解压上传，按大小给出有上限的总时限。完整读取并核对长度后才结束 DATA，再根据服务器响应确定结果。需要同步远端已发送副本时，单独限制并发，并从同一原件流式读取。

### 未读状态与通知

- SQLite v6 为未读作用域和 IMAP 待写回队列建立索引。全部已读在同一事务内选取实际未读 ID、更新邮件、重算会话并入队；撤销只针对返回的 ID。未确认的小批操作在事务内复核 50 封阈值，避免并发收信绕过确认。
- IMAP 每轮按序取最多 500 项，每个远端邮箱只选择一次，同类操作每 200 个 UID 压成区间；同一 UID 的相依操作保持顺序。同步检查最近 120 封及最多 240 封历史未读邮件，且不会用服务器旧标志覆盖本地待发送的操作；`IDLE` 实时唤醒在已初始化收件箱后仅快速同步 `INBOX`，所有控制/标志命令均受命令级超时保护并在超时后主动断开半开连接。
- SQLite 连接限制页缓存上限，列表分页采用 `1 + 2` 批量查询且仅返回列表所需字段。
- 增量收信提交后按来源、收件规则处理后的位置和智能归类后的实际位置判断。自动回复要求规则处理后仍在收件箱。收件规则、智能归类和来信自动化将未读新信移入自定义文件夹或归档时，按账户核对已提交的目标、未读状态与路径。工作台通过 `omnimail:mail:filed` 收到归类数量、邮箱短签、目标路径和跳转标识，系统通知另按设置与授权投递。队列在 1.8 秒内合并，最近 500 封按空间、账户和邮件 ID 去重，归类结果覆盖普通来信提醒。标为已读时按范围清理待弹队列，切换空间则全部清理。

仓库根目录统一管理跨端入口与 CI 工作流，各端（`desktop/`、`android/`、`ios/`）独立维护各自的源码与 `docs/` 文档系统。`desktop/` 是纯 Go 零 CGO 桌面后端模块，`desktop/frontend/` 是 React 19 + TypeScript 5.9 前端模块，支持 Windows 10/11 (x64)、macOS 12+ Universal 与主流 Linux 桌面 (`amd64` / `arm64`)。

```text
React 19 工作台 (src/services/backendClient.ts)
  → Wails v3 TypeScript 强类型绑定 & 异步事件总线 (omnimail:*)
  → desktop/main.go 注册的 14 个 Go Services + 受控本地媒体流 (/omnimail-cid/, /omnimail-attachment/, /omnimail-remote-image/)
  → internal/{profilemgr, accounts, oauth, mailproto, syncer, search, outbox, contacts, rules, ai, security, diagnostics, storage, musemail, workbuddymail, mcpserver, calendar, agentharness, updater}
  → %APPDATA%\OmniMail\bootstrap.json → getDataDir()\profiles\<profileId>\{mail.db, secrets.vault, settings.json, blobs/}
```

- **14 个可信边界 Wails v3 Service**：`DesktopService`、`ProfileService`、`AccountService`、`MailService`、`ComposeService`、`ContactService`、`RuleService`、`AiService`、`DiagnosticService`、`MuseMailService`、`WorkBuddyMailService`、`McpService`、`CalendarService`、`AgentService`；所有外部输入、网络协议交互、文件读写与凭据加解密均收敛在 Go 侧完成。
- **无云登录本地多空间与存储隔离**：每个本地空间拥有独立 `mail.db`（`modernc.org/sqlite` WAL + 外键 + FTS5 `trigram`）、独立 DPAPI 加密 `secrets.vault` 与独立 CAS 目录（`blobs/raw/*.eml.zst`、`blobs/attachments/`）；目录迁移或 ZIP 备份前自动暂停后台 `SyncWorker` 并执行 `PRAGMA wal_checkpoint(TRUNCATE)`。
- **双连接同步管线与安全闭环**：`SyncWorker` 入库管线通过 `MailPipelineCoordinator` 串联黑名单前置拦截、本地 SPF/DKIM/DMARC 启发式钓鱼检测、`.ics` 日程冲突计算、自动化规则引擎、联系人自动沉淀与 RFC3834 防循环休假回复；AI 网关强制经 5 步 `PrivacyGuard` 校验与正则脱敏后才发起 SSE 请求。
- **联系人对话聚合与引用剥离**：SQLite v13 新增 `message_participants` 物化表及写入/更新触发器，将邮件发件人、`to_json` 与 `cc_json` 同步展开为索引记录并回填存量邮件；回复草稿入队发件（`outbox.persistJob`）继承同账户父邮件的 `thread_id`、`in_reply_to` 与 `references_json`。SQLite v15/v16 新增反向标签覆盖索引 `idx_msg_labels_label`、窄摘要边表 `message_chat_digest(...) WITHOUT ROWID`（由无循环依赖叶子包 `internal/mailsignal` 在入库/发件时预计算自动信号、剥离引用预览与富排版标识，配正文变更失效触发器与带 8 MiB 预算及键集游标的低优回填）以及 `idx_msg_chat_recent`、`idx_msg_counts_cover`、`idx_msg_mb_recent` 覆盖索引。`internal/chatview` 列表查询通过 `idx_msg_chat_recent` 选出候选后仅读取 `messages` 正文之前的头部列与摘要边表（零溢出页穿透）；详情在全会话窄行完成去重、累计 `ccAdded` 与会话元数据聚合后按游标切页批量读取当页正文、附件与发件队列状态（仅首屏最新最多 5 条富排版气泡内联 HTML，其余经 `GetChatBubbleHTML` 按需读取并随外链图片拦截开关即时失效缓存）；`CollectUnreadMailIDs` 覆盖归档未读副本并排除非线程会话中的群聊邮件；`SyncWorker` 在零实际数据与标志变更的空轮询周期抑制冗余 `MailDelta` 广播。
- **全量历史回填与联系人定向回溯**：SQLite v14 新增 `full_sync_jobs` 表按账号持久化后台全量同步状态、是否包含垃圾邮件/废纸篓与断点进度。`SyncManager` 使用独立 2 槽信号量按文件夹优先级（`inbox` → `sent` → `archive` → `drafts`，可选追加 `spam` → `trash`）低优先级分段回填 IMAP/JMAP 历史邮件，不阻塞实时增量与 `IDLE`，每批前检查 512 MiB 可用磁盘空间并以 `IngestSourceBackfill` 静默入库（节流广播 `MailDelta` 与 `omnimail:sync:full-progress`）。对话视图由 `internal/chatview` 结合 `remote_mailboxes` 与 `full_sync_jobs` 评估历史完整度；按联系人定向回溯通过 IMAP `UID SEARCH`（`FROM`/`TO`/`CC` 去重）或 JMAP 过滤查询拉取缺失往来，且不改写 `remote_mailboxes.oldest_uid` 连续游标。
- **验证码管线**：增量收件首次入库后本地预筛，在有界异步槽中做本地提取或调用 Clairic（2.5 秒上限）；SQLite v12 的 `messages.otp_json` 条件更新成功后才广播 `omnimail:mail:otp-detected` 并分流桌面通知。Clairic 复用空间代理策略，每封仅一请求、一个 `text` 字段；服务端实际 Pass 数以 `usage.passes` 为准。`OtpService` 管理工作空间 Vault、连接测试和复制/已读回写；提取授权独立于 AI `PrivacyGuard`。
- **问答存储与回看**。SQLite v42 沿用 `ai_insights.chat_turns_json` 保存最近 10 轮，新增 `ai_chat_archive` 归档更早的完整问答。流式请求成功后，旧轮次归档和新问答追加在同一事务内完成，提交后发出完成事件。按邮件和游标每次读取 10 轮。清空单封问答与生成互斥，清空事务只处理问答和归档。旧版缺少可靠共享标记的记录仅供本机查看。
- **问答上下文**。`buildChatMemory` 只匹配当前工作空间、本封邮件、相同字段选择和个人记忆摘要的完整问答。近期最多 12 轮、合计 8000 字。回答中的历史总计最多 13200 字，按完整问答或完整要点取舍，优先保留近期对话、用户原话和相关原文。当前提问、个人偏好和邮件正文各有独立上限。输入预览只在本机读取，展示上次总结和语义来源、近期问答、本机匹配片段及尚未总结的最多 8 条早期要点。关闭历史共享时跳过检索，关闭期间的记录仅供本机查看。
- **自动总结与语义检索**。历史超出近期窗口或近期消息脱敏后仍需截短时，`AskMailStream` 通过隐私检查后，将总结和检索合并到同一请求。模型根据脱敏的提问、近期上下文、最多 64 轮编号要点和有长度限制的主题索引选择相关编号。整理输入按 JSON 编码后最多 22000 字，包含本机定位的原文节选。模型最多给出 5 个同义表达或译法，用于在本机查找长文中段和候选以外的问答。应用校验编号并结合精确匹配，按时间顺序取回最多 3 轮原文节选。首次整理最多 24 轮，此后每积累 6 轮待总结内容再更新，更正进入待总结区间时可提前更新，每次最多推进 24 轮。总结、主题、命中编号及节选位置随成功的回答一起保存，清空时一并删除。整理超时（15 秒）或响应无效时沿用已有总结和本机检索。整理前、正式回答前、推送分片和写入前复核共享范围与邮件权限。
- **可核对的对话记忆**。模型定位用户明确说出的决定、要求和待确认事项。应用逐条核对来源轮次与引文，从脱敏后的用户发言中取回原句，保留否定与条件。最多保留 8 项，更新只引用更早的有效事项。存储复用 SQLite v42 的问答记录，旧记录按需补取要点。已完成的同封请求按请求编号去重。清空遇到已取消的请求时等待写入退出，正常生成中仍阻止并发清空。
- **回复方向与个人偏好**。每次生成可带 `direction`，最多 1000 字，仅在本次拟稿请求使用。工作空间 `settings.json` 的 `aiPersonalMemory` 默认为空，最多 2000 字。拟稿、问答、正文分析和助写按需附加到用户消息，当前要求优先。摘要、翻译、日程提取、验证码及外部智能体沿用独立上下文。
- **保真邮件翻译**：阅读器与对话收件箱共享工作空间的默认翻译服务。Go 校验所选渠道，按需调用内置服务、Google 翻译、MyMemory、自建 LibreTranslate 或 AI 助手的当前模型。全部渠道执行敏感邮件分级守卫（高危钓鱼、PEM 私钥、垃圾箱/回收站及手动禁读永久硬拦截；验证码/密码重置软拦截允许用户单封脱敏放行并在发送前强制将验证码替换为 `[REDACTED_CODE]`，保留原文片段键用于 DOM 映射；含 `List-Unsubscribe` 等标准邮件头的订阅周报与纯概念提及长文不误判），仅按批发送当前邮件的可见文字和可选主题，不传 HTML、图片和附件。免费渠道先脱敏再切分，单批默认超时 8 秒，超时或临时服务错误退避重试一次，`Retry-After` 超过 3 秒则提示稍后重试。设计稿的默认端点值 `https://api.bilibili.com/x/intl/translate/v2` 是预设标识，实际使用[官方 Index-Translate 公开接口](https://github.com/bilibili/Index-Translate/blob/main/README_zh.md#推理)；自定义端点不跨服务回退且不跟随重定向。
- **渠道与并发**。Google 免密网页接口和 MyMemory 使用固定 HTTPS 地址，正文仅通过 POST 请求体发送。MyMemory 单段按 UTF-8 的 500 字节上限拆分。LibreTranslate 使用独立的 `translationLibreEndpoint`，默认连接 `http://127.0.0.1:5000/translate`。AI 复用已保存的模型、端点和凭据，缓存区分自定义端点。首批与后续批次可并行，单个长段也可并行翻译子块。多封邮件共用同渠道的请求上限，Google 和 AI 为 3，其他渠道为 2。连续短期限流后该邮件降至串行。按原文顺序提交已校验的译文，取消时保留已提交批次。
- **翻译检查点**：空间 SQLite v5 的 `mail_translations` 按邮件、目标语言、引擎及是否包含主题隔离，邮件删除时级联清理。旧库中同号的邮件修复记录迁入独立的 `mail_repair_history`。回填前检查内容摘要及敏感守卫，不恢复上次的临时放行。启动先报告去重后的总条数与已完成数，只把缺失段落交给引擎；每批校验、提交后经 Wails 推送增量。阅读器按工作空间、邮件和请求匹配，只更新文本，不注入模型生成的 HTML；取消保留已提交批次，完整命中不访问引擎。
- **Omni AI 邮件摘要与拟稿**：独立 Wails 入口均读取原文；摘要用界面语言，拟稿默认用原文语言，可在外文邮件选择中文。SQLite 分别合并两类字段，不覆盖对话，且仅摘要事务设置已摘要标记。`ReaderAi` 在主题下承载单封操作，`MailQuestion` 挂载到阅读区浮层。阅读自动摘要默认关闭，启用并展开摘要后对随后显式打开的邮件先查缓存、再防抖 300 ms。快捷分析使用 `AskMailStream` 的 `analysisOnly` 模式，跳过历史加载和问答写入。常规问答继续按邮件保存。仅自动纯摘要跳过逐次确认，仍强制执行总开关、敏感邮件守卫（自动摘要永不绕过软/硬拦截；手动摘要、拟稿与追问支持会话级单封脱敏放行并随时撤销，放行时无视本机 Ollama 豁免强制打码验证码）、正文裁剪和云端脱敏；拟稿与追问从不自动调用。
- **Omni AI 共享范围**。工作空间 `settings.json` 持久化字段开关，`aiIncludeSenderAndAttachments` 继续仅表示主题。Go 在单封隐私检查通过后按需匹配联系人主地址、别名及邮件显示名，收件、抄送各最多读取前 50 项，姓名限 80 字符。优先级限高、普通、低。`AskMailStream` 按共享范围筛选历史，旧版仅有主题标记的问答按旧范围匹配。手动写信、翻译、验证码和智能体使用各自的数据路径。
- **通讯录重复审阅**：同名、`+alias` 分组仅作为候选，组标识绑定当前成员；忽略结果和 `contact_aliases` 均保存在当前工作空间。批量合并在单个事务内重验候选、迁移备用邮箱并更新主联系人，不修改邮件。往来历史按主邮箱与备用邮箱精确匹配邮件参与者，新邮件同步优先更新备用邮箱的归属联系人。
- **邮件阅读与首次同步状态**：阅读器使用后端合并空间级配置、单封放行和钓鱼风险后的实际图片策略。授权码、手动 IMAP、浏览器 OAuth（收到回调即自动收起）及 WorkBuddy / Muse 智能体邮箱接入均统一汇入右下角 `ConnectSyncDock` 悬浮进度区，后台异步完成握手核验与首次拉取；OAuth 回调入库前强制复核发起时的活跃空间 ID 防跨空间写串，协议探测失败按 `failurePhase` 与 `actionKind` 精确区分配置缺失、浏览器取消与协议握手被拒（保持已授权步骤绿态并提供开启 IMAP / 管理微软主别名直达外链）；连接失败常驻支持点击回填原表单、证书指纹或完整 4 步探测报告，首次同步完成 3.5 秒自然淡出，敏感草稿凭据仅驻留内存并在入库、关闭或切空间/锁屏时立即清零。
- **Outlook 授权码兑换与 IMAP 诊断**：兑换授权码时显式重申浏览器已请求的权限，继续用 PKCE 且不提交客户端密钥。IMAP 失败步骤将排查建议与脱敏、限长的协议详情分开显示；开启 IMAP 是排查选项，不代表读到了邮箱端的开关状态。微软返回 `User is authenticated but not connected` 时，用户可确认主邮箱地址；兼容路径携带 `login_hint`、仅请求邮件与离线权限，并用该邮箱完成 IMAP/SMTP 核验，不依赖 ID Token 推断邮箱地址。
- **IMAP 探测定位**：在失败详情中注明服务器问候、认证命令或目录命令；连接或认证阶段在 TCP 建连后失败时，同时注明实际直连、代理隧道或回退直连路径。诊断不记录协议报文，也不改变探测顺序。
- **Outlook 发件回退**：收件依旧使用 Exchange IMAP。收到 SMTP `535 5.7.139` 且备用 SMTP 未通过时，用有效委托 `Mail.Send` 的独立 Microsoft Graph 令牌发件；不能取得 Graph 权限时保留仅收件。SQLite v7 记录发件路径，OAuth 令牌统一在工作区凭据盒内加密保存，串行处理 Exchange/Graph 刷新令牌轮换。Graph 仅向微软官方端点提交出站 MIME；密送头仅在 Graph HTTPS 请求中生成，基础 MIME 和 SMTP 投递保持不变。请求体上限 4 MiB；提交结果不确定时不自动重发。
- **空间级代理与 Gmail 发件回退**：`ProfileService` 校验并持久化三模式配置；`internal/sysproxy` 在切空间或保存后更新 IMAP、SMTP、OAuth 令牌请求、JMAP、AI、翻译和更新器的路由。自定义端点不接受明文账号密码，外部连接只经自定义代理，回环地址例外；未知邮箱域只预填服务器地址，不通过系统 DNS 执行 MX/SRV 发现。外部浏览器授权页遵循浏览器自己的网络设置。Gmail 的 HTTPS 兜底不绕过代理，也不因 SMTP 认证或证书错误降级；连接失败且尚未交付邮件时才换通道。SQLite v11 扩展 `accounts.send_mode`，保留 JMAP v10 数据与外键。Gmail API 上传现有 MIME 的副本，密送头仅加入出站请求，已发送副本由 Gmail 自动归档；上传后若未收到响应，不自动重发。
- **JMAP**：`internal/jmap` 处理 Session、成批 RPC、Blob、Submission 和 SSE，复用系统代理与 TLS 指纹校验。`internal/accounts` 将 JMAP 凭据存入独立的加密槽，并绑定远端账户 ID；SQLite v10 为账户和邮件新增协议字段，保留 v8/v9 的 MCP 迁移。SSE 只触发同步，游标在入库成功后提交；过期时重新查询离线窗口并核对已缓存的旧邮件。不支持 SSE 的账户继续轮询。复用发件队列和 MIME，提交结果不明确时停止自动重发。
- **日历与待办联动**：SQLite v24 为每个空间的 calendar_events 增加 completed_at。日历和待办共用时间区间查询与变更事件。完成和恢复以当前空间、账户 ID、日程 UID 定位，独立于邀请答复状态。普通与重复日程完成后均不领取提醒，恢复后按原规则在到期窗口提醒；相同 UID 跨邮箱跳转按账户 ID 与 UID 精确匹配。详见[日历与待办](../product/calendar.md)。
- **重复邀请与提醒**。SQLite v32 为 `calendar_events` 增加 `schedule_json`，保存日级及以上的重复规则和相对开始时间的显示提醒。桌面日历按窗口展开，全天日期用 UTC 零点存储，提醒按本机时区计算。`pending_invite_repairs` 登记升级前的候选邮件，后台分批或读信时从原件恢复，事务中复核账户、原件和邮件状态，复用邀请版本及组织者校验。
- **本地日历与邀请**：SQLite v19 扩展 `calendar_events`、草稿邀请字段及范围索引，回填旧事件的原邮件关联，并兼容本地 Alpha 31 使用的早期日历 v18。IMAP/JMAP 共用 iCalendar 解析；同步先写邮件，提交后按 `(UID, account_id)` 应用版本更新、取消或受限回执。写信邀请的 MIME、发件任务和本地日程复用同一发件事务；AI 提取复用当前空间的隐私守卫及 BYOK 网关，候选与日历持久化分离。
- **窗口与开屏**：先恢复普通窗口的位置和尺寸，再在 WebView 运行时就绪后恢复上次的最大化状态。`GetBootstrapState` 仅做 O(1) 卷可用空间探测（全目录体积递归统计延迟至显式调用 `GetStorageInfo`），配合 SQLite v21 `idx_msg_acc_size_cover` / `idx_att_msg_ready_size` 覆盖索引单次 `GROUP BY` 聚合与单账号按主键查询消除冷启动正文溢出页扫描；普通冷启动等待页面可见后播放开屏，并在满足最小品牌时长与首屏空间/账户/主列表真实水合就绪（含 4s 安全上限与未注水态骨架屏防误闪）后同步揭幕；显式静默启动和已运行窗口的托盘唤醒不重播。NSIS 全新安装时将组件页勾选的开机自启、静默驻留托盘及向导语言写入目标数据目录的初始 `preferences.json`（已有配置不覆盖），冷启动同步从 Windows `Run` 注册表识别 `--silent-tray` 参数；首次启动精简欢迎首屏仅确认外观主题、界面语言与单行协议留痕，避免与安装向导重复询问。
- **Windows 系统通知、单实例与跨端 `mailto:` 协议唤醒**：Wails 单实例判定早于数据目录、SQLite、凭据盒及空间后台服务；macOS 额外监听 `ApplicationLaunchedWithUrl`（`kAEGetURL`）与 `ApplicationOpenedWithFile` 并经 `handleExternalOpenArg` 统一合并冷启动载荷或单通道推送 `omnimail:desktop:intent`，前端按 RFC 6068 解析并一次性原子创建预填草稿（含 PIN 锁屏挂起与 0 邮箱引导）。转发进程移交前台权限；针对 Wails v3 的隐藏消息窗口，回退使用有时限的 `WM_COPYDATA` 转发。主窗口先恢复 WebView2 显示，再请求置前；静默启动在首次可见且 WebView 就绪后恢复最大化。
- **通知跳转与隐私**：Windows 启动时绑定 `SetCurrentProcessExplicitAppUserModelID("OmniMail")`，直接调用 WinRT（纯 Go、无 PowerShell 子进程）并通过 `CustomActivator` CLSID（`LocalServer32` + 独立 MTA 线程 `CoRegisterClassObject` 实现纯 Go `IClassFactory`/`INotificationActivationCallback`）在进程内直接接收 Toast 前台激活并拉起窗口（未运行时由 COM 冷启动唤醒）；NSIS 安装完成与静默更新统一经 `explorer.exe` 降权启动避免管理员完整性级别隔离，同时通过 `ChangeWindowMessageFilterEx` 放行跨完整性级别 `WM_COPYDATA` 并支持 `--toast-com-activator` 轻量 COM 中继，且保留 `omnimail://` 与 `mailto:` 注册；主窗口唤醒结合 `ShowWindow`、`AttachThreadInput` 与 Z-Order 轻推确保置前。macOS 使用 `UNUserNotificationCenter`，Linux 通过 D-Bus `org.freedesktop.Notifications`（无会话总线时回退 `notify-send`）投递。通知合并时取最新一封邮件的本地空间/账户/邮件 ID，激活参数不包含邮件元数据；测试及 MCP 通知只唤醒。冷启动和实时激活共享同一路径，受空间 PIN、服务端空间与账户校验约束；解锁后清除遮蔽筛选并定位，删除的邮件降级到收件箱。
- **BYOK 端点与密钥边界**：Go 统一解析模型发现、连通性测试和聊天请求的端点；官方预设不可覆盖，兼容网关密钥按空间、提供方及规范化端点隔离。模型发现按厂商协议请求并限制响应体和分页，不透传上游错误正文。测试使用临时表单值，不修改活动配置。
- **滚动视口**：固定高度容器为长内容保留独立纵向滚动区。`FadeScroll` 在内容溢出时显示悬浮滑块，支持滚轮、键盘、点击轨道和拖动。`ResizeObserver` 跟踪内容与视口变化。独立列表和 `FadeTextarea` 文本域使用原生滚动条，底部渐隐只在下方还有内容时出现。
- **Muse Mail 独立网页登录与只读边界**：`MuseMailService` 与 `internal/musemail` 独立于常规 IMAP/OAuth 体系运行。Windows 侧创建独占临时用户数据目录的原生沉浸暗色 WebView2 登录宿主（DWM 暗色标题栏/圆角、顶部 `30px` 原生 GDI 安全信任条、DPI 感知 `480×680` 智能偏左定位），禁用主机桥接、WebMessage 与 DevTools，按固定 HTTPS 官方认证域白名单限制导航，并通过轻量本地 Cookie 探测识别 `hatch_sess` 就绪后自动触发单次验证与自动关窗；Go 侧通过显式限定 `http/1.1` ALPN 且遵循环境变量与 Windows WinINet 注册表代理（HTTP `CONNECT` / `SOCKS5`）的 `uTLS` 拨号层，在同一 Noise XX + Protobuf WSS 连接上核验 `@muse.ai` 身份并串行执行只读白名单路由（单帧、分片聚合与累计响应边读边限），数据仅驻留当前活跃空间内存，切空间、PIN 锁屏、断开或退出时立即销毁连接、会话与临时目录，不写入 SQLite/CAS，也不进入统一收件箱、AI、规则或发件队列。
- **WorkBuddy Agent 邮箱原生 REST 边界**：`WorkBuddyMailService` 与 `internal/workbuddymail` 通过标准库 `net/http` 完成浏览器状态轮询授权、并发单飞 `401` 刷新重试、每日配额响应头提取、`bluemonday` HTML 净化、两步 `confirmation_token` 删除与 25MB 上限 Base64 流式附件解码另存；Token 套件仅加密保存在当前空间的 `secrets.vault`，不写入 `accounts` 表或 SMTP 发件通道。
- **本地 HTTP MCP 服务与发信审批边界**：`McpService` 与 `internal/mcpserver` 基于标准库 `net/http` 仅监听 `127.0.0.1:<port>` 提供 MCP Streamable HTTP（`2025-03-26` / `2024-11-05`）接口，严格校验 `Host`/`Origin` 防 DNS Rebinding、限制单请求体 `1 MiB`，并以常量时间比对绑定活跃空间的 `SHA-256` 密钥哈希（SQLite v8 `mcp_clients`）；空间非活跃、PIN 锁屏或紧急暂停时立即熔断拒绝。外部 V1 工具严格排除 `MuseMail` 内存会话与任意本地路径挂附件，仅返回净化纯文本并对主题摘要与正文统一执行 `ClassifySensitiveMail`（硬拦截屏蔽、软拦截默认 `RedactOTPValues` 打码）；`send_draft` 按策略进入 `mcp_send_approvals`（10 分钟桌面审批卡 `McpSendApprovalDock`）或受每小时配额限制的受控直发，入队统一复用 `outbox_jobs` 且强制保留不少于 10 秒撤销窗口与无正文系统通知，`mcp_audit_logs` 仅保留最近 500 条脱敏摘要。
- **本机集成密钥与 API 边界**：SQLite v17 为 `mcp_clients` 新增接入方式及显式全邮箱标志。`/api/v1` 与 `/mcp` 同端口、共用鉴权和读取逻辑，但校验密钥入口；MCP 按授权筛选工具。元数据检索不会读正文命中或返回摘要，会话在查询和去重前按账号边界收窄。通讯录作为空间级资源单独授权；HTTP API 无任何写入接口。 设置页通过 `ListMailMcpTools` 读取工具路由对应的权限、附加权限、全邮箱要求、内置专用标记、后台可用性和只读 HTTP 路径。前端结合每把密钥的授权和发信策略预览接口。实际调用由服务端继续按请求校验。
- **多智能体统一驱动与会话临时 MCP 遥控边界**：SQLite v20 新增 `agent_sessions` 与 `agent_turns` 按空间保存多轮对话与工具轨迹，`AppSettings` 扩展 `agentActiveEngine`、`agentCredentialMode` 与严格拒绝根盘/UNC/敏感系统目录的 `agentKnowledgeDir`。`internal/agentharness` 通过 `CodexDriver`（`codex app-server` JSON-RPC）、`AntigravityDriver`（`agy acp` 协议自动拒绝非 `omnimail` 权限请求）与 `ClaudeDriver`（`claude -p stream-json` + `--strict-mcp-config` 0600 临时配置与原生写盘/Shell 工具黑名单）统一纳管子进程，Windows 绑定 `JobObject`（`KILL_ON_JOB_CLOSE` + `CREATE_NO_WINDOW`）、Unix 启用独立进程组并将 `cwd` 锁定于只读资料库或空沙箱目录。每轮对话由 `mcpserver.IssueInternalAgentTurnLease` 签发纯内存临时 Bearer 令牌（外置 `McpEnabled=false` 时自动在 `127.0.0.1:0` 拉起仅接受临时令牌的内部回环监听，不放行外部持久密钥；切空间/锁屏/回合结束瞬时吊销），固定强制 `AllowOTPPlaintext=false` 与 `SendPolicyApproval`，并通过新增 `get_workspace_context`、`ui_navigate`、`ui_open_compose_prefill`、`ui_highlight_messages`、`list_calendar_events`、`upsert_calendar_event` 六项工具配合 `useAgentUiBridge` 完成跨屏可视化协同与全量审计。

### Omni AI 内置智能体

- `AgentService` 将前台和后台的内置任务交给 `internal/omniagent`。Eino ADK 的 `ChatModelAgent` 和 `Runner` 负责模型与工具循环、结果回填、挂起和受限重试。`internal/ai` 负责模型协议和流式校验。应用在每一步核验资料与权限，恢复时将检查点中未完成的调用交回 ADK。前台任务超时保留检查点，点击或输入「继续」复用同一运行记录。邮件追问按会话和服务核验原任务与共享版本，按邮箱和原信身份转换跨轮编号。最近讨论的邮件关联同一对象的用户要求，独立保存检索游标。单封操作有歧义时通过 `request_input` 挂起，处理用户补充后重新核对目标。关键词检索按邮箱、时间和收信位置翻页。读信快捷操作由 AI 服务直接处理。[ADR-010](../decisions/ADR-010-omni-eino-adk.md)
- 设置获取模型列表时解析每个模型明确声明的思考档位及默认值。`GetOmniModelOptions` 在侧栏异步复用当前工作空间的模型列表，首次缺失时按需获取。会话缓存按渠道、端点与密钥摘要隔离，设置重新获取后整体替换。`Probe` 只读缓存。侧栏按完整模型 ID 展示有序选项，缺少具体档位时跟随模型默认值。手动选择按工作空间、服务商和模型记忆，提交时后端比对当前模型声明。显式选择参与去重，随 `OmniProgress` 进入检查点，续接沿用原值。默认省略强度字段。兼容网关按聊天补全协议请求，实际支持取决于模型。渠道拒绝该字段时提示选择默认。协议字段参考 [OpenAI](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)、[DeepSeek](https://api-docs.deepseek.com/api/create-chat-completion/)、[Claude](https://platform.claude.com/docs/en/build-with-claude/effort) 和 [Gemini](https://ai.google.dev/api/generate-content)。
- 运行快照从已校验的串行工具批次取首个待执行工具名。侧栏结合已读标记和步骤记录显示进度，按本轮有效起点计算秒数，排除人工等待。正文开始、审批、暂停与终态收起动效。模型内部推理和参数保留在协议边界内。
- 侧栏将执行模式和视图随任务一起提交。外部发信审批卡按展开的智能体面板宽度留出操作空间。普通前台会话通过 `internal/mcpserver` 的内置会话目录向 ADK 注册业务工具，直接在 Go 进程内调用业务路由。手动确认和全自动共用工具声明、参数校验、资料投影、业务检查与写入回执。执行时校验当前工作空间、资料版本和共享设置。[ADR-011](../decisions/ADR-011-omni-approval-modes.md)
- 关键词检索在授权前固定邮箱范围、时间区间与关键词。`internal/search` 按收信时间分页，匹配发件人、主题、正文或摘要，每页最多五封可共享邮件。同一封邮件复用来源编号。工作空间 `search_mailbox` 可省略关键词，`order` 支持 `asc` 或默认 `desc`，以收信时间和邮件 ID 稳定排序。升序游标含方向标记，续页核对原方向。
- `search_mailbox` 支持 `keywords` 数组，`field` 选择匹配字段，`match` 控制组内任一或全部命中。与 `sender`、`subject`、各操作符和邮箱范围取交集。主题清单 `view=subjects` 每批至多 100 封，按序列化体积提前换页。返回可共享的主题、定位标识、引用、数量和 `complete`。会话内相同任务的重复读信与检索复用已授权结果，查询条件、页码和正文偏移参与核对。
- `ui_navigate` 指定邮件时按工作空间和邮箱授权复核原信及实际目录。前端与资料按钮、协作窗共用 `useAgentMailNavigation`，复用通知的详情定位和已读逻辑。阅读区选中状态提交后，用请求编号、工作空间、邮箱及邮件标识确认。新导航、锁定或切换空间会使旧请求失效。后端在请求截止时间内最多等待 8 秒，缺少确认时返回失败。
- 工具参数纠错复用注册目录中的 JSON Schema，向模型返回具体原因、字段约束和已注册工具名。无效原参数和任意工具名在保存前清除。侧栏用 `invalid` 展示参数需修正及原因，兼容旧版 `invalid_call`。连续三轮全部参数无效时停止自动尝试，有正常调用进展时重新计数。
- SQLite v43 保存运行、步骤、来源版本、记忆和写入映射。v39 补齐提案确认记录和自动化引擎设置。前台回复按流式协议接收，界面按消息编号、步骤序号和正文更新序号合并进度。完整答复复核后写入历史。用户决定由本机复核。去重、超时和回退路径见 [ADR-009](../decisions/ADR-009-omni-agent.md)。
- 侧栏调用 `GetOmniHistory` 分页读取会话。首屏显示最近的问答，向前翻页时保留阅读位置。运行中的预览通过权限复核后合入当前页。记忆检索在工作空间数据库中独立执行，覆盖共享范围内的历史记录。

### 桌面智能体资料与协作窗

- 命令行智能体在当前工作空间的临时 MCP 会话按需读取已授权业务类别。工具目录与实际查询复用权限判断。`read_business_data` 使用固定字段和参数化条件，支持按资源、邮箱、ID 和游标读取。外部连接另行签发权限。
- `SearchReferences` 提供本地候选，发给驱动的引用只携带类型、ID 和必要的邮箱标识。普通发起和排队提交均使用本轮快照，手动选择优先于当前视图。`SteerWithReferences` 可向运行中的 Codex 补充新目标；上传附件随本轮直接发送，补充指令不支持追加附件。
- 命令行智能体与 Omni AI 共用 `internal/agentupload` 解析上传引用，核对数据库记录与版本哈希，提取文字并限制单轮数量与总量。图片按各协议发送：Codex 使用本轮临时 `localImage` 文件并在结束后清理，Claude / CodeBuddy 使用 stream-json 图片块，Antigravity 使用 ACP `image` 块。命令工具按工作空间「命令行与高级权限」开关判定（默认开启，旧配置按设置版本迁移）：关闭时硬拦截，开启时逐次确认且不写会话授权缓存；前台会话与后台自动化均可用，后台仅放行命令逐条确认，等待期间将运行记录置为等待确认并通知，快捷技能与只读续接除外。[ADR-004](../decisions/ADR-004-multi-agent-copilot-mcp.md)
- 智能体输入框的上传图片通过只读 `/omnimail-upload/<id>` 加载缩略图与全屏灯箱：仅接受当前活跃工作空间、`omni_uploads` 中的图片记录和 32 位十六进制 ID，核对文件大小与 SHA-256 版本哈希后流式返回；TIFF 转为浏览器可显示的 PNG/JPEG 并设置 `nosniff`、CSP、私有缓存与 ETag。拖入本地文件经 `agent-composer` 拖放目标与 Wails 落盘桥接暂存，和文件选择共用单轮数量及图片上限。发送后的用户消息在 `agent_turns.attachments_json`（v51）保存上传元数据，气泡内显示图片缩略图、灯箱与文件标签，历史、重启与分支会话保留。
- 邮件附件按记录 ID 解析归属，复用附件缓存、原始邮件及 IMAP/JMAP 下载通道。`internal/documentread` 在本地提取文字，支持按字符续读和文件摘要校验。图片可按原始坐标裁剪，其他文件可按字节续读。本地资料库通过 `agentKnowledgeDir` 关联当前工作空间的文件夹。`list_knowledge_files` 和 `read_knowledge_file` 使用 `os.Root` 约束相对路径，外部客户端以 `read_knowledge` 获取只读权限。外部知识库由智能体已接入的独立服务提供。
- `omnimail:agent:activity` 按空间、会话、回合和调用 ID 在内存中传递开始、结束与有限预览。独立的 `AgentToolTrace` 记录审计状态。结束回合、锁定或切换工作空间时取消关联读取。
- Wails 业务事件总线向主窗口定向分发事件。`/?window=agent-companion` 单独挂载轻量视图，主窗口按递增序号下发状态，展开后传递当前选中项预览和步骤列表。Go 端按调用窗口、空间生命周期和回合校验操作。窗口先隐藏，收到首帧尺寸后按显示器工作区定位并置顶。锁定或切换空间时销毁窗口，仅将拖动坐标写入 `agent-companion.json`。

### Codex API provider 接入

Codex 连接沿用 Codex CLI 自己生效的模型、provider 和凭据，不读取 Omni AI 的模型服务设置。探测结合 account/read 的 requiresOpenaiAuth 与 config/read 中当前 provider 的 Responses 配置，识别 API Key 和使用 Bearer 凭据的自定义中转。无 OpenAI 账号的 API provider 仍从 Codex 的模型目录取选项，侧栏不显示登录拦截或订阅额度。复用本机凭据时允许传递 OPENAI_API_KEY，隔离凭据模式不继承该环境变量。

### Codex 会话与外部插件

SQLite v27 按工作空间保存 `agent_automations` 和 `agent_automation_runs`。v35 为早期工作空间补齐提案来源 `proposed_by`，已有任务的来源默认为空，待确认提案须禁用且未排期。v39 为早期 Omni 预览版工作空间补建 `omni_automation_settings` 和 `omni_proposals`，保留已有配置。没有引擎设置的旧任务继续使用 Codex。

SQLite v40 在 `automation_specs` 保存事件和条件树，`automation_rule_hits` 随邮件或规则删除，迁移时回填保留中的命中记录。收件、手动归类和自动化共用 `internal/conditions`。增量来信、收件规则命中与业务状态变化在业务事务中记录订阅事件。调度器按工作空间派发，补查到期、数量和资料库变化。定时计划推进与入队同事务完成。运行上下文保存引用、事件值及到期时间。领取时再次校验任务、对象、条件和权限。

SQLite v41 用 `automation_edits` 关联助手的修改建议、原任务和原版本。前台 Omni AI 与内置命令行智能体共用 `internal/automation` 的目录查询、字段合并与校验逻辑。建议进入待确认状态。确认修改时在同一事务中复核原版本、启停状态与运行状态，更新原任务并移除建议。保留原编号与运行历史。

SQLite v53 为早期 v52 工作空间补齐配置版本，按任务当前版本回填并更新执行快照触发器。v52 用 `automation_execution` 保存引擎、选项、配置版本、归档状态与管理建议的来源回合。管理操作在事务中重读原任务、校验版本、消费建议并改变状态或入队。`automation_activity` 保存执行快照、起止时间、试跑与原执行编号。`automation_receipts` 通过草稿和审批编号关联发件箱状态。按任务分页和按会话查询共用一份记录。追问沿用原会话，重新执行按当前授权核对原引用并建立新记录。

Omni AI 使用已确认的服务、模型、凭据摘要和共享策略版本。每轮校验共享范围与来源。显式授权的后台操作由 Omni 与命令行智能体共用读写工具白名单。试跑收窄到只读并跳过本地动作与下游任务。

`AgentService` 在当前空间串行启动智能体会话，命令行任务单次超时 15 分钟。纯本地任务在智能体处理期间也可执行。智能体成功后继续执行本地操作，操作和同步队列用同一保存点回滚，并抑制自身写操作再次触发。发送检查在进入发件箱的事务内复核草稿、命中规则及确认版本。外部客户端可分别获准提交待确认提案和运行已绑定的指定任务。[自动化接入](../development/LOCAL_INTEGRATIONS.md#定时和来信自动化)

`AgentService` 按当前空间的本地会话 ID 取回 Codex 线程 ID。`internal/agentharness` 按线程、回合和输出项合并流式事件。SQLite v26 新增 `agent_sessions.archived` 和 `agent_turns.progress_json`，用于保存归档状态、计划与用量。问题、补充指令等待状态和临时授权随回合结束释放。前端队列驻留在当前工作空间内存中，排队时的选中项仅绑定到本轮 MCP 授权，实际取信时重新检查邮件和邮箱权限。

外部客户端由 `internal/mcpbridge` 提供本机 stdio 入口。主程序在初始化 Wails 前识别 `--omnimail-mcp-stdio`，按连接 ID 加载系统保护的授权，访问回环 MCP 服务。详细取舍见 [ADR-007](../decisions/ADR-007-local-agent-plugins.md)。
