import type { Dispatch, SetStateAction } from "react";
import type { FolderId, MailFilterTab } from "../types/mail";
import { resolveMailTab } from "./unreadScope";

export function createMailScopeActions({
  setActiveFolder,
  setActiveAccountId,
  setActiveLabelId,
  setFilterTab,
  setSearchQuery,
  setCheckedIds,
}: {
  setActiveFolder: Dispatch<SetStateAction<FolderId>>;
  setActiveAccountId: Dispatch<SetStateAction<string | null>>;
  setActiveLabelId: Dispatch<SetStateAction<string | null>>;
  setFilterTab: Dispatch<SetStateAction<MailFilterTab>>;
  setSearchQuery: (query: string) => void;
  setCheckedIds: (ids: string[]) => void;
}) {
  return {
    selectFolder(f: FolderId) {
      setActiveFolder(f);
      setFilterTab((tab) => resolveMailTab(tab, f));
      setActiveLabelId(null);
      setSearchQuery("");
      setCheckedIds([]);
    },
    selectAccount(id: string | null) {
      setActiveFolder((prev) => (prev.startsWith("imap:") ? "inbox" : prev));
      setActiveAccountId((prev) => (prev === id ? null : id));
      setCheckedIds([]);
    },
    setAccountFilter(id: string | null) {
      setActiveFolder((prev) => (prev.startsWith("imap:") ? "inbox" : prev));
      setActiveAccountId(id);
      setCheckedIds([]);
    },
    selectLabel(id: string) {
      setActiveLabelId((prev) => (prev === id ? null : id));
      setSearchQuery("");
      setCheckedIds([]);
    },
  };
}
