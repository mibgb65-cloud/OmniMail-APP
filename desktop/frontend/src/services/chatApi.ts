import * as MailService from "../../bindings/omnimail/services/mailservice";
import {
  buildDemoChatDetail,
  buildDemoChatList,
} from "../data/chatDemoQueries";
import { setDemoPeerCategoryOverride } from "../data/chatDemoHelpers";
import { isWailsDesktop } from "../state/storageHelpers";
import type { EmailAccount } from "../types/account";
import type {
  ChatConversationDetail,
  ChatConversationList,
  ChatConversationQueryInput,
} from "../types/chat";
import type { ContactBackfillOutcome } from "../types/fullSync";
import type { MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import {
  mapChatConversationItem,
  mapChatDetail,
  normalizeChatTone,
} from "./chatMapper";
import {
  chatPageApi,
  type ChatBubbleHtmlResult,
  type ChatConversationPageQuery,
  type ChatConversationPageResult,
} from "./chatPageApi";

export type {
  ChatBubbleHtmlResult,
  ChatConversationPageQuery,
  ChatConversationPageResult,
};

export const chatApi = {
  ...chatPageApi,
  async listConversations(
    query: ChatConversationQueryInput,
    demoFallback: {
      mails: MailItem[];
      contacts: ContactItem[];
      accounts: EmailAccount[];
    },
  ): Promise<ChatConversationList> {
    if (!isWailsDesktop()) {
      return buildDemoChatList(
        demoFallback.mails,
        demoFallback.contacts,
        demoFallback.accounts,
        query,
      );
    }
    const res = await MailService.ListChatConversations({
      keyword: query.keyword ?? "",
      accountIds: query.accountIds?.length ? query.accountIds : undefined,
      folder: query.folder || undefined,
      labelIds: query.labelIds?.length ? query.labelIds : undefined,
      tab: query.tab ?? "direct",
      vipBoost: query.vipBoost,
    });
    return {
      vipPins: (res.vipPins ?? []).map((p) => ({
        peerKey: p.peerKey,
        contactId: p.contactId,
        displayName: p.displayName,
        primaryEmail: p.primaryEmail,
        avatarText: p.avatarText || "U",
        avatarTone: normalizeChatTone(p.avatarTone),
        unreadCount: p.unreadCount ?? 0,
      })),
      items: (res.items ?? []).map(mapChatConversationItem),
      directCount: res.directCount ?? 0,
      groupCount: res.groupCount ?? 0,
      automatedCount: res.automatedCount ?? 0,
      automatedUnread: res.automatedUnread ?? 0,
      automatedPreview: res.automatedPreview,
    };
  },

  async getConversationDetail(
    peerKey: string,
    accountIds: string[],
    demoFallback: {
      mails: MailItem[];
      contacts: ContactItem[];
      accounts: EmailAccount[];
    },
  ): Promise<ChatConversationDetail | null> {
    if (!isWailsDesktop()) {
      return buildDemoChatDetail(
        peerKey,
        demoFallback.mails,
        demoFallback.contacts,
        demoFallback.accounts,
        accountIds,
      );
    }
    const res = await MailService.GetChatConversation(
      peerKey,
      accountIds.length ? accountIds : null,
    );
    return mapChatDetail(res);
  },

  async markConversationRead(
    peerKey: string,
    accountIds: string[],
  ): Promise<string[]> {
    if (!isWailsDesktop()) return [];
    return (
      (await MailService.MarkChatConversationRead(
        peerKey,
        accountIds.length ? accountIds : null,
      )) ?? []
    );
  },

  async bindContactAlias(contactId: string, aliasEmail: string): Promise<void> {
    if (!isWailsDesktop()) return;
    await MailService.BindChatContactAlias(contactId, aliasEmail);
  },

  async setPeerCategory(
    peerKey: string,
    category: "direct" | "automated" | "auto",
  ): Promise<void> {
    if (!isWailsDesktop()) {
      setDemoPeerCategoryOverride(peerKey, category);
      return;
    }
    await MailService.SetChatPeerCategory(peerKey, category);
  },

  async backfillContactHistory(
    peerKey: string,
    accountIds: string[],
  ): Promise<ContactBackfillOutcome> {
    if (!isWailsDesktop()) {
      return { fetchedCount: 0, scannedBoxes: 1, remainingBoxes: 0 };
    }
    const res = await MailService.BackfillChatContactHistory(
      peerKey,
      accountIds.length ? accountIds : null,
    );
    return {
      fetchedCount: res?.fetchedCount ?? 0,
      scannedBoxes: res?.scannedBoxes ?? 0,
      remainingBoxes: res?.remainingBoxes ?? 0,
    };
  },
};
