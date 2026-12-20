import * as MailService from "../../bindings/omnimail/services/mailservice";
import { countLabelUsage } from "../components/mail/labelPopoverLogic";
import { INITIAL_MAILS } from "../data/mails";
import { isWailsDesktop } from "../state/storageHelpers";

export interface ScopedMailCounts {
  folders: Record<string, number>;
  labels: Record<string, number>;
}

function normalizeCountMap(
  raw: Record<string, number | undefined> | null | undefined,
): Record<string, number> {
  const out: Record<string, number> = {};
  for (const [k, v] of Object.entries(raw ?? {})) {
    if (typeof v === "number") out[k] = v;
  }
  return out;
}

function buildDemoScopedCounts(accountId: string): ScopedMailCounts {
  const scoped = accountId
    ? INITIAL_MAILS.filter((m) => m.accountId === accountId)
    : INITIAL_MAILS;
  return {
    folders: {
      inbox: scoped.filter((m) => m.unread && m.folder === "inbox").length,
    },
    labels: countLabelUsage(scoped),
  };
}

export const mailCountsApi = {
  async getScopedCounts(accountId = ""): Promise<ScopedMailCounts> {
    if (!isWailsDesktop()) {
      return buildDemoScopedCounts(accountId);
    }
    const res = await MailService.GetFolderCounts(accountId);
    // 兼容并行绑定生成前后的 FolderCounts 结构，避免依赖尚未生成的 labels 字段类型
    const payload = res as {
      counts?: Record<string, number | undefined> | null;
      otherFolderUnread?: Record<string, number | undefined> | null;
      labels?: Record<string, number | undefined> | null;
    };
    return {
      folders: {
        ...normalizeCountMap(payload.otherFolderUnread),
        ...normalizeCountMap(payload.counts),
      },
      labels: normalizeCountMap(payload.labels),
    };
  },

  async getFolderCounts(accountId = ""): Promise<Record<string, number>> {
    const { folders } = await mailCountsApi.getScopedCounts(accountId);
    return folders;
  },
};
