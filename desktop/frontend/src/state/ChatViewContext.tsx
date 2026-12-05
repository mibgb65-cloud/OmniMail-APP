import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { t } from "../i18n";
import { chatApi, contactApi } from "../services/backendClient";
import type { ChatBubble, ChatTabId } from "../types/chat";
import { useApp } from "./AppContext";
import { useSyncChatPeerBridge } from "./chatPeerNavigation";
import { isWailsDesktop } from "./storageHelpers";
import { useChatComposerActions } from "./useChatComposerActions";
import { useChatPrefsState } from "./useChatPrefsState";
import { useChatRichControls } from "./useChatRichControls";
import { useChatTranslations } from "./useChatTranslations";
import { useChatViewData } from "./useChatViewData";

function useChatViewController() {
  const {
    workspace,
    mailStore,
    mailViewMode,
    setMailViewMode,
    mailDeltaTick,
    composeStore,
    sendMailWithUndo,
    toastStore,
  } = useApp();
  const externalView =
    mailViewMode && setMailViewMode
      ? { mode: mailViewMode, setMode: setMailViewMode }
      : undefined;
  const {
    prefs,
    viewMode,
    setViewMode,
    defaultViewMode,
    setDefaultViewMode,
    setStripQuotesEnabled,
    setVipPinBoost,
    setProfileSidebarOpen,
  } = useChatPrefsState(workspace.screen, externalView);

  const [activeTab, setActiveTab] = useState<ChatTabId>("direct");
  const [topicFilter, setTopicFilter] = useState<string | null>(null);
  const [collapsedTopics, setCollapsedTopics] = useState<
    Record<string, boolean>
  >({});
  const [expandedQuoteIds, setExpandedQuoteIds] = useState<
    Record<string, boolean>
  >({});
  const [inChatSearchOpen, setInChatSearchOpen] = useState(false);
  const [inChatQuery, setInChatQuery] = useState("");

  const data = useChatViewData({
    enabled: workspace.screen === "mail" && viewMode === "chat",
    activeTab,
    vipPinBoost: prefs.vipPinBoost,
    searchQuery: mailStore.searchQuery,
    activeAccountId: mailStore.activeAccountId,
    activeFolder: mailStore.activeFolder,
    activeLabelId: mailStore.activeLabelId,
    mails: mailStore.mails,
    contacts: workspace.contacts,
    accounts: workspace.accounts,
    mailDeltaTick: mailDeltaTick ?? 0,
    blockRemoteImages: workspace.settings.blockRemoteImages,
    markMailRead: mailStore.markRead,
  });

  const composer = useChatComposerActions({
    enabled: workspace.screen === "mail" && viewMode === "chat",
    selectedPeerKey: data.selectedPeerKey,
    detail: data.detail,
    accounts: workspace.accounts,
    defaultSendAccountId: workspace.settings.defaultSendAccountId,
    mailStore,
    composeStore,
    toastStore,
    sendMailWithUndo,
    reloadAllChat: data.reloadAllChat,
  });

  const activeMailIds = useMemo(
    () => new Set((data.detail?.messages ?? []).map((m) => m.id)),
    [data.detail?.messages],
  );

  const rich = useChatRichControls({
    profileId: workspace.activeProfileId ?? "default",
    blockRemoteImages: workspace.settings.blockRemoteImages,
    activeMailIds,
    activeTab,
    setActiveTab,
    setSelectedPeerKey: data.setSelectedPeerKey,
    mailStore,
    toastStore,
    reloadAllChat: data.reloadAllChat,
  });

  const translations = useChatTranslations(
    workspace.activeProfileId ?? "default",
    workspace.settings,
    toastStore,
  );
  useSyncChatPeerBridge({
    profileId: workspace.activeProfileId ?? "default",
    items: data.listData.items,
    primaryEmail: data.detail?.conversation.primaryEmail,
    selectedPeerKey: data.selectedPeerKey,
    setSelectedPeerKey: data.setSelectedPeerKey,
  });

  const bindAlias = useCallback(
    async (rawEmail: string) => {
      const email = rawEmail.trim().toLowerCase();
      const contactId = data.detail?.conversation.contactId;
      if (!contactId || !email.includes("@")) return false;
      if (isWailsDesktop()) {
        await chatApi.bindContactAlias(contactId, email);
        workspace.setContacts(await contactApi.listContacts());
      } else {
        workspace.setContacts((prev) =>
          prev.map((c) =>
            c.id === contactId
              ? {
                  ...c,
                  alternateEmails: [
                    ...new Set([...(c.alternateEmails ?? []), email]),
                  ],
                }
              : c,
          ),
        );
      }
      toastStore.pushToast({
        tone: "success",
        title: t("chat.aliasBoundToast", { email }),
      });
      await data.reloadAllChat();
      return true;
    },
    [data, toastStore, workspace],
  );

  return {
    viewMode,
    setViewMode,
    defaultViewMode,
    setDefaultViewMode,
    stripQuotesEnabled: prefs.stripQuotesEnabled,
    setStripQuotesEnabled,
    vipPinBoost: prefs.vipPinBoost,
    setVipPinBoost,
    profileSidebarOpen: prefs.profileSidebarOpen,
    setProfileSidebarOpen,
    activeTab,
    setActiveTab,
    topicFilter,
    setTopicFilter,
    collapsedTopics,
    toggleCollapsedTopic: (k: string) =>
      setCollapsedTopics((p) => ({ ...p, [k]: !p[k] })),
    expandedQuoteIds,
    toggleExpandedQuote: (id: string) =>
      setExpandedQuoteIds((p) => ({ ...p, [id]: !p[id] })),
    inChatSearchOpen,
    setInChatSearchOpen,
    inChatQuery,
    setInChatQuery,
    bindAlias,
    ...data,
    ...composer,
    ...rich,
    quoteReplyBubble: (bubble: ChatBubble) => {
      rich.expandAutomatedComposer(data.selectedPeerKey);
      composer.quoteReplyBubble(bubble);
    },
    ...translations,
  };
}

export type ChatViewContextValue = ReturnType<typeof useChatViewController>;
const ChatViewContext = createContext<ChatViewContextValue | null>(null);
export function ChatViewProvider({ children }: { children: ReactNode }) {
  return (
    <ChatViewContext.Provider value={useChatViewController()}>
      {children}
    </ChatViewContext.Provider>
  );
}
export function useOptionalChatView() {
  return useContext(ChatViewContext);
}
export function useChatView() {
  const ctx = useContext(ChatViewContext);
  if (!ctx) throw new Error("useChatView must be used inside ChatViewProvider");
  return ctx;
}
