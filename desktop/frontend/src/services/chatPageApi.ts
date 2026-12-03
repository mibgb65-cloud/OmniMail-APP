import type { ChatBubbleDTO } from "../../bindings/omnimail/internal/chatview/models";
import * as MailService from "../../bindings/omnimail/services/mailservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type { ChatBubble } from "../types/chat";
import { mapChatBubble } from "./chatMapper";

export interface ChatConversationPageQuery {
  peerKey: string;
  accountIds: string[];
  beforeCursor: string;
  limit?: number;
}

export interface ChatConversationPageResult {
  messages: ChatBubble[];
  hasMoreOlder: boolean;
  nextBeforeCursor: string;
  totalMessageCount: number;
}

export interface ChatBubbleHtmlResult {
  mailId: string;
  bodyHtml: string;
  hasRemoteImages: boolean;
  remoteImagesAllowed: boolean;
}

interface RawChatPageResponse {
  messages?: ChatBubbleDTO[] | null;
  hasMoreOlder?: boolean;
  nextBeforeCursor?: string;
  totalMessageCount?: number;
}

interface RawChatBubbleHtmlResponse {
  mailId?: string;
  bodyHtml?: string;
  hasRemoteImages?: boolean;
  remoteImagesAllowed?: boolean;
}

interface ExtendedChatMailService {
  GetChatConversationPage?: (query: {
    peerKey: string;
    accountIds?: string[];
    beforeCursor?: string;
    limit?: number;
  }) => Promise<RawChatPageResponse | null>;
  GetChatBubbleHTML?: (
    mailId: string,
  ) => Promise<RawChatBubbleHtmlResponse | null>;
}

const chatMailService = MailService as unknown as ExtendedChatMailService;

export const chatPageApi = {
  async getConversationPage(
    params: ChatConversationPageQuery,
  ): Promise<ChatConversationPageResult> {
    if (
      !isWailsDesktop() ||
      typeof chatMailService.GetChatConversationPage !== "function"
    ) {
      return {
        messages: [],
        hasMoreOlder: false,
        nextBeforeCursor: "",
        totalMessageCount: 0,
      };
    }
    const res = await chatMailService.GetChatConversationPage({
      peerKey: params.peerKey,
      accountIds: params.accountIds.length ? params.accountIds : undefined,
      beforeCursor: params.beforeCursor || undefined,
      limit: params.limit ?? 30,
    });
    return {
      messages: (res?.messages ?? []).map(mapChatBubble),
      hasMoreOlder: Boolean(res?.hasMoreOlder),
      nextBeforeCursor: res?.nextBeforeCursor ?? "",
      totalMessageCount: res?.totalMessageCount ?? 0,
    };
  },

  async getBubbleHtml(
    mailId: string,
    fallbackHtml = "",
  ): Promise<ChatBubbleHtmlResult> {
    if (
      !isWailsDesktop() ||
      !mailId ||
      typeof chatMailService.GetChatBubbleHTML !== "function"
    ) {
      return {
        mailId,
        bodyHtml: fallbackHtml,
        hasRemoteImages: false,
        remoteImagesAllowed: false,
      };
    }
    const res = await chatMailService.GetChatBubbleHTML(mailId);
    return {
      mailId: res?.mailId || mailId,
      bodyHtml: res?.bodyHtml ?? "",
      hasRemoteImages: Boolean(res?.hasRemoteImages),
      remoteImagesAllowed: Boolean(res?.remoteImagesAllowed),
    };
  },
};
