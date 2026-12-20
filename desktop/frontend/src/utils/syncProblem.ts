import type { TranslationKey } from "../i18n/index.ts";

// 同步摘要只展示用户能处理的原因，原始错误留给诊断日志。
export function syncProblemKey(detail = ""): TranslationKey {
  if (/ERR_PROXY_UNREACHABLE/.test(detail)) return "networkProxy.testFailed";
  if (/ERR_DISK_FULL|no space left|disk full|磁盘空间不足/i.test(detail))
    return "errors.ERR_DISK_FULL";
  if (/ERR_AUTH_EXPIRED|AUTHENTICATIONFAILED|授权已过期/i.test(detail))
    return "topbar.popDefaultAuthReason";
  if (/ERR_CERT_UNTRUSTED|证书不受信任/i.test(detail))
    return "errors.ERR_CERT_UNTRUSTED";
  if (/超时|timeout|timed out|deadline exceeded/i.test(detail)) {
    return /拉取邮件|下载|未返回完整正文|fetch/i.test(detail)
      ? "topbar.downloadTimeout"
      : "topbar.connectionTimeout";
  }
  if (/未返回完整正文/.test(detail)) return "topbar.incompleteMessage";
  if (/unexpected EOF|connection reset|连接中断/i.test(detail))
    return "topbar.connectionLost";
  if (/ERR_NETWORK_OFFLINE/.test(detail)) return "errors.ERR_NETWORK_OFFLINE";
  if (/ERR_CONN_FAILED|无法连接|连接.*失败/.test(detail))
    return "errors.ERR_CONN_FAILED";
  return "topbar.syncFailed";
}
