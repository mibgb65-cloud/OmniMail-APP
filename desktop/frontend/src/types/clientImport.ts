import type { ClientSelection } from "../../bindings/omnimail/internal/mailimport/models";
import type { Source } from "../../bindings/omnimail/internal/mailimport/clients/models";
import type { EmailAccount } from "./account";

export type DiscoveryMode = "auto" | "folder" | "files";
export interface MailClientPreview {
  id: string;
  sources: Source[];
  notices: string[];
}
export interface ClientImportRequest {
  previewId: string;
  selections: ClientSelection[];
}
export interface Choice {
  checked?: boolean;
  accountId?: string;
}
export type Choices = Record<string, Choice>;

// 连接和首次同步可能晚于扫描返回。仅显式操作写入选择，其余行始终按最新账户重算。
export function mapClientSources(
  sources: Source[],
  accounts: Pick<EmailAccount, "id" | "email">[],
  choices: Choices,
  initialAccountId?: string,
) {
  const byEmail = new Map<string, string>();
  const known = new Set(accounts.map((a) => a.id));
  for (const account of accounts) {
    const email = account.email.trim().toLowerCase();
    if (email) byEmail.set(email, byEmail.has(email) ? "" : account.id);
  }
  return sources.map((source) => {
    const match = byEmail.get(source.email.trim().toLowerCase()) || "";
    const choice = choices[source.id];
    const target = choice?.accountId ?? (match || source.archiveId);
    // 未连接或地址有歧义时使用后端分配的专属本地归档，避免落到错误邮箱。
    const accountId =
      known.has(target) || target === source.archiveId ? target : "";
    const checked =
      choice?.checked ??
      Boolean(
        accountId && (!initialAccountId || accountId === initialAccountId),
      );
    return {
      source,
      accountId,
      checked,
      matched: Boolean(accountId && accountId === match),
    };
  });
}
export type ClientRow = ReturnType<typeof mapClientSources>[number];
