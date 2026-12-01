package mailproto

// OTPLabelPattern 同步验证码识别与敏感邮件守卫的标签覆盖，不在两个流程之间共享授权。
const OTPLabelPattern = `(?i)验证码|動態口令|动态口令|校验码|驗證碼|一次性(?:密码|口令|密碼)|認証コード|確認コード|ワンタイム(?:パスワード|コード)|인증\s*(?:번호|코드)|일회용\s*비밀번호|\b(?:(?:verification|security|login|sign[ -]?in|authentication|confirmation|access)\s+(?:code|passcode)|one[ -]time\s+(?:code|passcode|password)|OTP)\b`
