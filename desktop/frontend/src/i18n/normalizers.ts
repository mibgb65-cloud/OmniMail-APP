import type { LanguageCode } from "../types/settings.ts";

const BUILTIN_GROUP_EN: Record<string, string> = {
  核心项目组: "Core Team",
  设计评审: "Design Review",
  财务与法务: "Finance & Legal",
  外部供应商: "External Vendors",
};

const BUILTIN_TEXT_EN: Record<string, string> = {
  "任务已停止。": "Task stopped.",
  "回复中断，请重试。": "The response was interrupted. Try again.",
  "已取消本次请求。": "Request canceled.",
  "已清空关联问答，任务已停止。": "Q&A cleared. Task stopped.",
  "确认已过期，请重新提交任务。": "The request expired. Submit the task again.",
  "任务已中断，可以继续。": "Task interrupted. You can resume it.",
  "执行中断，请检查后继续。":
    "Task interrupted. Review the steps before resuming.",
  "运行时间已到，请缩小任务范围。": "This task timed out. Try a smaller task.",
  "资料或共享设置已变化，请重新选择资料后提问":
    "Sources or sharing settings changed. Select your sources again.",
  "模型返回的内容不完整或格式有误，请重试":
    "The model returned an incomplete or invalid response. Try again.",
  "无法完成任务，请检查模型连接或重新选择资料。":
    "Check the model connection or select your sources again.",
  "模型服务请求超时，请检查网络后重试":
    "The model timed out. Check your connection and try again.",
  "无法连接到模型服务，请检查网络、服务地址或本地服务是否已启动":
    "Could not connect to the model. Check your connection and the service address.",
  个人工作空间: "Personal Workspace",
  个: "P",
  未填写公司: "No company",
  联系人: "Contact",
  通讯录: "Directory",
  "（无主题）": "(No subject)",
  "（此邮件无正文内容）": "(No message body)",
  待回复: "Reply needed",
  所有邮箱已同步: "All accounts synced",
  "正在同步…": "Syncing…",
  同步部分受阻: "Sync partially blocked",
  首次同步即将开始: "Starting initial sync…",
  "正在连接收件服务器…": "Connecting to incoming server…",
  "正在读取邮件文件夹…": "Discovering mail folders…",
  "正在同步收件箱邮件…": "Syncing inbox messages…",
  "正在同步 JMAP 邮件…": "Syncing JMAP mail…",
  "JMAP 同步失败": "JMAP sync failed",
  "JMAP 连接验证通过": "JMAP connection verified",
  "已确定 Session 端点": "Session endpoint found",
  "JMAP Session 鉴权通过": "JMAP Session authenticated",
  "Mail 与 Submission 均可用": "Mail and Submission are available",
  "Mail 可用；服务器未提供 Submission，账户只能收件":
    "Mail is available; sending is not supported",
  "SSE 实时推送可用": "SSE live push is available",
  "实时推送暂不可用，将改用定时轮询":
    "Live push is unavailable; the app will use polling",
  "请核对邮箱域名，或手动填写 JMAP Session URL":
    "Check the email domain or enter a JMAP Session URL",
  "请核对令牌、密码或服务器证书":
    "Check the token, password, or server certificate",
  "请确认服务器已启用 JMAP Mail 能力":
    "Check that JMAP Mail is enabled on the server",
  "无法读取邮箱文件夹，请检查 JMAP 访问权限":
    "Could not list folders; check JMAP access permissions",
  "请检查 JMAP 实时推送权限": "Check JMAP live push permissions",
  "465 端口受限，已自动切换为 587 STARTTLS 发信通道":
    "Port 465 is blocked. Sending switched to STARTTLS on port 587.",
  "SMTP 端口受限，已自动切换为 Gmail API（HTTPS 443）发信":
    "SMTP ports are blocked. Sending switched to the Gmail API over HTTPS 443.",
  "收件已验证，Gmail HTTPS 发信可用":
    "Incoming mail verified. Gmail sending over HTTPS is available.",
  "代理无法建立连接，请检查代理地址、端口和节点":
    "The proxy could not connect. Check its address, port, and server.",
  "无法通过当前代理连接发件服务器，请检查代理地址、端口和节点":
    "The proxy could not reach the outgoing mail server. Check the proxy address, port, and server.",
  "当前网络或代理节点可能屏蔽 SMTP 端口（465/587）。请配置代理、切换支持 SMTP 的节点，或改用支持 HTTPS 443 发信的 Google OAuth 授权。":
    "The network or proxy may block SMTP ports 465 and 587. Configure another proxy that supports SMTP, or use Google OAuth to send over HTTPS 443.",
  "请在 Google Cloud 项目中启用 Gmail API，并重新授权。":
    "Enable the Gmail API in your Google Cloud project, then authorize again.",
  邮箱同步已完成: "Mailbox sync complete",
  未能读取邮箱凭据: "Could not read mailbox credentials",
  未能连接收件服务器: "Could not connect to incoming server",
  未能读取邮件文件夹: "Could not read mail folders",
  邮件文件夹同步失败: "Mail folder sync failed",
  部分邮件文件夹同步失败: "Some mail folders failed to sync",
  预览: "Preview",
  "QQ 邮箱": "QQ Mail",
  网易邮箱: "NetEase Mail",
  "Linux Do 邮箱": "Linux Do Mail",
  "iCloud 邮件": "iCloud Mail",
};

export function localizeContactGroup(
  group: string,
  lang: LanguageCode,
): string {
  if (lang !== "en-US") return group;
  return BUILTIN_GROUP_EN[group] ?? group;
}

export function localizeBuiltinText(raw: string, lang: LanguageCode): string {
  if (!raw) return raw;
  if (lang !== "en-US") return raw;
  if (BUILTIN_TEXT_EN[raw]) return BUILTIN_TEXT_EN[raw];
  if (BUILTIN_GROUP_EN[raw]) return BUILTIN_GROUP_EN[raw];

  const syncMatch = raw.match(
    /^(?:正在同步|Syncing)\s+(\d+)\s*(?:个邮箱|accounts?)…$/i,
  );
  if (syncMatch) {
    const n = Number(syncMatch[1]);
    return `Syncing ${n} ${n === 1 ? "account" : "accounts"}…`;
  }
  const snoozeMatch = raw.match(/^提醒：(.+)$/);
  if (snoozeMatch) return `Snoozed · ${snoozeMatch[1]}`;
  const meetMatch = raw.match(/^会议 · (.+)$/);
  if (meetMatch) {
    const map: Record<string, string> = {
      已接受: "Accepted",
      暂定: "Tentative",
      已拒绝: "Declined",
    };
    return `Meeting · ${map[meetMatch[1]] ?? meetMatch[1]}`;
  }
  const schedMatch = raw.match(/^定时 · (.+)$/);
  if (schedMatch) return `Scheduled · ${schedMatch[1]}`;
  return raw;
}

export function isSyncLabelActive(syncLabel: string): boolean {
  return (
    syncLabel.startsWith("正在同步") ||
    syncLabel.toLowerCase().startsWith("syncing")
  );
}

export function isSyncLabelHealthy(syncLabel: string): boolean {
  return syncLabel === "所有邮箱已同步" || syncLabel === "All accounts synced";
}

export function isSyncLabelBlocked(syncLabel: string): boolean {
  return syncLabel === "同步部分受阻" || syncLabel === "Sync partially blocked";
}

function translateSecurityClause(clause: string): string {
  if (clause.includes("发件域身份认证未通过")) {
    return "Sender domain authentication failed (DMARC / SPF+DKIM), indicating likely spoofing";
  }
  if (clause.includes("部分发件服务器签名校验未通过")) {
    return "Partial sender authentication check failed — verify sender identity before acting";
  }
  const spoof = clause.match(/发件人显示名伪装为其他域名邮箱（([^）]+)）/);
  if (spoof) {
    return `Display name impersonates another domain (${spoof[1]}) that does not match the actual sender`;
  }
  if (clause.includes("Punycode")) {
    return "Detected Punycode (xn--) lookalike domain — watch out for brand impersonation";
  }
  const replyTo = clause.match(/回复地址域名（([^）]+)）与发件人域名不一致/);
  if (replyTo) {
    return `Reply-To domain (${replyTo[1]}) differs from the sender domain`;
  }
  const anchor = clause.match(
    /正文链接显示为\s+(\S+)，实际指向可疑域名\s+(\S+)/,
  );
  if (anchor) {
    return `Link text displays ${anchor[1]} but points to ${anchor[2]}`;
  }
  const ext = clause.match(/包含高危可执行或脚本附件（\.([^）]+)）/);
  if (ext) {
    return `Contains high-risk executable or script attachment (.${ext[1]}) — do not run blindly`;
  }
  const dbl = clause.match(/检测到双扩展名伪装附件（([^）]+)）/);
  if (dbl) {
    return `Detected disguised double-extension attachment (${dbl[1]})`;
  }
  return clause;
}

export function localizeSecurityWarning(
  warning: { level: "warning" | "danger"; title: string; detail: string },
  lang: LanguageCode,
): { title: string; detail: string } {
  if (lang !== "en-US") {
    return { title: warning.title, detail: warning.detail };
  }
  const title =
    warning.level === "danger"
      ? "High-risk phishing warning"
      : "Verify sender & links";
  const clean = warning.detail.trim().replace(/[。.]+$/, "");
  if (!clean) return { title, detail: warning.detail };
  const parts = clean
    .split("；")
    .map((s) => s.trim())
    .filter(Boolean)
    .map(translateSecurityClause);
  return { title, detail: `${parts.join("; ")}.` };
}
