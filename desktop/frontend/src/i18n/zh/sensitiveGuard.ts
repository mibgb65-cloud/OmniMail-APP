export const aiSensitiveGuard = {
  softBlockTitle: "已暂停 AI 分析",
  softBlockDefaultReason: "这封邮件可能含有验证码或密码重置链接。",
  softBlockRedactionNote:
    "邮件尚未发送给 AI。继续前，OmniMail 会在本机隐藏验证码、手机号和银行卡号。",
  softBlockAllowBtn: "隐藏敏感信息后分析",
  softBlockFooter: "仅在本次使用期间对这封邮件生效，可随时撤销。",
  hardBlockTitle: "AI 无法分析这封邮件",
  hardBlockDefaultReason: "为保护敏感信息，已限制 AI 访问这封邮件。",
  hardBlockLockedHint: "邮件内容不会发送给 AI。",
  overrideActiveLabel: "已授权 AI 分析隐藏敏感信息后的邮件",
  overrideRevokeBtn: "撤销授权",
};

export const translationSensitiveGuard = {
  privacyGuardBadge: "隐私保护",
  hardBlockedBadge: "无法翻译",
  softBlockedDefaultNote: "邮件可能含有验证码或登录信息，已暂停自动翻译。",
  softBlockedWithReason: "已暂停自动翻译。{reason}",
  hardBlockedDefaultNote: "为保护敏感信息，这封邮件无法发送给翻译服务。",
  translateAnywayBtn: "隐藏敏感信息后翻译",
  overriddenBadge: "已隐藏敏感信息",
  revokeOverrideBtn: "撤销授权",
};

export const sensitiveGuardErrors = {
  ERR_AI_SENSITIVE_SOFT_BLOCKED:
    "邮件可能含有验证码或密码重置链接。可隐藏敏感信息后继续。",
};
