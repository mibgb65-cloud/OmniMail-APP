import type { WorkBuddyMailboxStatus } from "../../types/workbuddy";

const STATUS_LABELS: Record<string, [string, string]> = {
  running: ["正常", "Active"],
  not_bound: ["未开通", "Not activated"],
  deactivated: ["已停用", "Deactivated"],
  suspended: ["已暂停", "Suspended"],
  banned: ["已封禁", "Banned"],
  deleted: ["已删除", "Deleted"],
  revoked: ["已撤销授权", "Revoked"],
  auth_failed: ["授权失败", "Auth failed"],
};

export function formatWorkBuddyMailboxStatus(
  status: WorkBuddyMailboxStatus,
  isEn: boolean,
): string {
  return (
    STATUS_LABELS[status]?.[isEn ? 1 : 0] ?? (isEn ? "Unavailable" : "异常")
  );
}
