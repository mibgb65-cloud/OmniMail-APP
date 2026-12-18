# 从垃圾邮件或回收站直接移入自定义文件夹

状态：Completed

## 需求和范围

用户反馈从 IMAP 垃圾箱直接移到自定义文件夹后邮件来回跳动、源目录仍可见。核对桌面端垃圾邮件和回收站的目录识别、移动队列、服务器命令和本地同步。使用合成邮件与本机 IMAP 测试服务。

## 计划与验证

- 对照协议及现有目录移动测试，分别验证源目录、目标目录、后续同步和列表状态。
- 复现后修复有证据的路径，补充回归测试，核对重试、并发和已有数据的处理。
- 运行相关测试和仓库的 task verify，记录结果及验证边界。

## 复现和改动

- 模拟仅有 IMAP4rev1 的服务，原写回路径在第三次失败后把邮件放回原目录。补上 UID COPY 确认后按源 UID 标记删除的兼容路径。支持 MOVE 时优先使用 UID MOVE，支持 UIDPLUS 时才定向清除。同步和回填跳过待删除的源邮件。
- 目录发现优先信任特殊用途标记和已有名称映射，再识别顶层中文别名。迁移原自定义目录的缓存、队列目标和会话计数，提交后通知刷新。修复目录内星标筛选返回其他目录邮件的问题。
- 缺少 COPYUID 时暂存后续操作。重新连接先核对源 UID，目标回读时复用原记录，并用原件指纹处理缺少或重复的 Message-ID。对源 UID 已消失、目标存在唯一匹配且没有待处理操作或受保护关联的旧重复缓存，随同步更新列表与索引。

## 验证结果

- 在桌面目录运行 `go test ./internal/syncer -run 'TestJunk|TestCloudFolder|TestIMAPPoll|TestEmptyIMAP|TestPST' -count=1` 通过。覆盖两种源目录、三类服务器能力、单封与批量、断线重试、两种目录同步顺序、状态跟随与旧缓存保护。
- 使用 Node.js 22.19.0、pnpm 12.6.0，在仓库根目录运行 `task verify APP_BINARY=bin/omnimail-imap-check.exe` 通过。验证构建使用独立文件名。复核时，正在运行的开发程序与验证构建的 SHA-256 一致。
- 实机只读核对目录与队列汇总、登录前 CAPABILITY。最近同步后源目录与自定义目录的本地绑定数和服务器计数一致，移动队列为空。移动写入测试使用本机 IMAP 服务和合成邮件，真实邮箱单封移动的命令往返未直接验证。未发布。

相关文档见[文件夹与同步](../../../../../product/INBOX_FOLDERS.md)、[桌面端架构](../../../../../architecture/OVERVIEW.md)、[RFC 6851 §3.3](https://www.rfc-editor.org/rfc/rfc6851#section-3.3)、[RFC 4315 §2.1](https://www.rfc-editor.org/rfc/rfc4315#section-2.1) 与 [RFC 6154 §2](https://www.rfc-editor.org/rfc/rfc6154#section-2)。

实现提交 `097c926`。
