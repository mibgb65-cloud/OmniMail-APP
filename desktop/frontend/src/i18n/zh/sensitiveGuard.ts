export const aiSensitiveGuard = {
  softBlockTitle: "疑似敏感邮件已暂缓",
  softBlockBadge: "软拦截 · 可放行",
  guardEvidenceLabel: "触发依据（仅本地判定）",
  softBlockDefaultReason: "正文或主题命中验证码、动态口令或密码重置特征",
  softBlockRedactionNote:
    "默认未向模型发送任何内容。放行前系统会在本地自动将验证码、手机号、卡号替换为 [REDACTED_CODE] 等脱敏占位符。",
  softBlockAllowBtn: "脱敏后仅本次允许 AI 分析",
  softBlockFooter: "仅对当前会话本封邮件生效 · 可随时撤销",
  hardBlockTitle: "高危/私钥邮件不可调用 AI",
  hardBlockBadge: "硬拦截",
  hardBlockDefaultReason:
    "高危钓鱼风险、PEM 私钥、垃圾箱/回收站或手动禁读邮件受强制隔离保护",
  hardBlockDesc:
    "为防止私钥泄露或钓鱼诱导，本封邮件已在本地永久隔离，不会向任何模型或外部服务发送内容。",
  hardBlockLockedHint: "已永久锁定 · 不可临时放行",
  overrideActiveLabel: "已脱敏放行本封邮件 · 验证码已本地打码",
  overrideRevokeBtn: "撤销",
};

export const translationSensitiveGuard = {
  privacyGuardBadge: "隐私保护",
  hardBlockedBadge: "硬拦截",
  softBlockedDefaultNote:
    "检测到疑似验证码/登录凭据（默认跳过自动外发），若确认需要翻译可脱敏后仅本次翻译。",
  softBlockedWithReason:
    "{reason}（默认跳过自动外发），若确认需要翻译可脱敏后仅本次翻译。",
  hardBlockedDefaultNote:
    "高危/私钥或受保护邮件已永久锁定，不可发送至翻译引擎。",
  translateAnywayBtn: "仍要翻译",
  overriddenBadge: "已脱敏放行",
  revokeOverrideBtn: "撤销放行",
};

export const sensitiveGuardErrors = {
  ERR_AI_SENSITIVE_SOFT_BLOCKED:
    "检测到疑似验证码或密码重置邮件，默认已暂缓外发；如需继续可脱敏后仅本次放行",
};
