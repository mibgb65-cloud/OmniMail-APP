import {
  useCallback,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react";
import type { FolderId, MailFilterTab, MailItem, MailOtp } from "../types/mail";
import { EMPTY_ADV_SEARCH, type AdvancedSearchCriteria } from "./mailFilter";
import {
  isUnfilteredSearch,
  notificationFolder,
  withNotificationAnchor,
} from "./notificationMailAnchor";

interface SelectionState {
  clearFocus: () => void;
  mails: MailItem[];
  loaded: boolean;
  activeFolder: FolderId;
  activeAccountId: string | null;
  activeLabelId: string | null;
  filterTab: MailFilterTab;
  searchQuery: string;
  advSearch: AdvancedSearchCriteria;
  selectedMailId: string;
  setActiveFolder: (folder: FolderId) => void;
  setActiveAccountId: (id: string | null) => void;
  setActiveLabelId: (id: string | null) => void;
  setFilterTab: (tab: MailFilterTab) => void;
  setSearchQuery: (query: string) => void;
  setAdvSearch: (search: AdvancedSearchCriteria) => void;
  setSelectedMailId: (id: string) => void;
  setCheckedIds: (ids: string[]) => void;
  setMails: Dispatch<SetStateAction<MailItem[]>>;
  resetPages: () => void;
  reloadMessages: () => Promise<void>;
}

export function useNotificationMailSelection(state: SelectionState) {
  const [anchor, setAnchor] = useState<MailItem>();
  const [scrollKey, bumpScroll] = useState(0);
  const clear = useCallback(() => setAnchor(undefined), []);
  const pinned =
    anchor?.id === state.selectedMailId &&
    anchor.accountId === state.activeAccountId &&
    notificationFolder(anchor.folder) === state.activeFolder &&
    !state.activeLabelId &&
    !state.searchQuery &&
    state.filterTab === "all" &&
    isUnfilteredSearch(state.advSearch)
      ? anchor
      : undefined;
  return {
    clear,
    pinned,
    scrollKey,
    visibleMails: withNotificationAnchor(
      state.loaded ? state.mails : [],
      pinned,
    ),
    actions: {
      updateOtp: (id: string, otp: MailOtp) => {
        setAnchor((item) => (item?.id === id ? { ...item, otp } : item));
        state.setMails((mails) =>
          mails.map((mail) => (mail.id === id ? { ...mail, otp } : mail)),
        );
      },
      show: (item: MailItem | null) => {
        state.clearFocus();
        state.setActiveFolder(notificationFolder(item?.folder));
        state.setActiveAccountId(item?.accountId ?? null);
        state.setActiveLabelId(null);
        state.setSearchQuery("");
        state.setFilterTab("all");
        state.setAdvSearch(EMPTY_ADV_SEARCH);
        state.setCheckedIds([]);
        state.setSelectedMailId(item?.id ?? "");
        state.setMails(item ? [item] : []);
        setAnchor(item ?? undefined);
        bumpScroll((n) => n + 1);
        state.resetPages(); // 新作用域重新加载，并使滚动中的旧请求失效。
      },
      read: (id: string) => {
        setAnchor((item) =>
          item?.id === id ? { ...item, unread: false } : item,
        );
        state.setMails((mails) =>
          mails.map((item) =>
            item.id === id ? { ...item, unread: false } : item,
          ),
        );
        void state.reloadMessages();
      },
    },
  };
}
