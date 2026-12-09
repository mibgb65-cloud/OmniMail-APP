import type { Dispatch, SetStateAction } from "react";
import type { FolderId } from "../types/mail";

export function createMailScopeActions({
  setActiveFolder,
  setActiveAccountId,
  setActiveLabelId,
  setSearchQuery,
  setCheckedIds,
}: {
  setActiveFolder: (f: FolderId) => void;
  setActiveAccountId: Dispatch<SetStateAction<string | null>>;
  setActiveLabelId: Dispatch<SetStateAction<string | null>>;
  setSearchQuery: (query: string) => void;
  setCheckedIds: (ids: string[]) => void;
}) {
  return {
    selectFolder(f: FolderId) {
      setActiveFolder(f);
      setActiveLabelId(null);
      setSearchQuery("");
      setCheckedIds([]);
    },
    selectAccount(id: string | null) {
      setActiveAccountId((prev) => (prev === id ? null : id));
      setCheckedIds([]);
    },
    setAccountFilter(id: string | null) {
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
