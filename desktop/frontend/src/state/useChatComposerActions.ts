import { useCallback, useState } from "react";
import type { EmailAccount } from "../types/account";
import type {
  ChatBubble,
  ChatConversationDetail,
  ChatGroupSuggestion,
  ChatPendingQuestion,
} from "../types/chat";
import {
  appendQuestionAnswerStub,
  appendQuotedLine,
  buildCapsuleSendPayload,
  openSuggestedGroupCompose,
  promoteChatComposeDraft,
  resolveChatComposeTargets,
} from "./chatComposerHelpers";
import { useChatCapsuleMedia } from "./useChatCapsuleMedia";
import { useChatOutboxActions } from "./useChatOutboxActions";
import type { useComposeStore } from "./useComposeStore";
import type { useMailStore } from "./useMailStore";
import type { FullSendPayload } from "./useSendMailAction";
import type { useToasts } from "./useToasts";

interface ComposerActionsParams {
  enabled: boolean;
  selectedPeerKey: string;
  detail: ChatConversationDetail | null;
  accounts: EmailAccount[];
  defaultSendAccountId: string;
  mailStore: ReturnType<typeof useMailStore>;
  composeStore: ReturnType<typeof useComposeStore>;
  toastStore: ReturnType<typeof useToasts>;
  sendMailWithUndo: (payload: FullSendPayload) => void;
  reloadAllChat: () => Promise<void>;
}

export function useChatComposerActions(p: ComposerActionsParams) {
  const { selectedPeerKey, detail } = p;
  const [draftByPeer, setDraftByPeer] = useState<Record<string, string>>({});
  const [anchorByPeer, setAnchorByPeer] = useState<Record<string, string>>({});
  const [accountByPeer, setAccountByPeer] = useState<Record<string, string>>(
    {},
  );
  const [newTopicMode, setNewTopicMode] = useState(false);
  const [newTopicSubject, setNewTopicSubject] = useState("");
  const [ccOpen, setCcOpen] = useState(false);
  const [ccInput, setCcInput] = useState("");
  const [inlineAiOpen, setInlineAiOpen] = useState(false);
  const [checkedQuestionIds, setCheckedQuestionIds] = useState<
    Record<string, boolean>
  >({});

  const media = useChatCapsuleMedia(selectedPeerKey, p.toastStore);
  const composerText = draftByPeer[selectedPeerKey] ?? "";
  const setComposerText = useCallback(
    (next: string) => {
      if (selectedPeerKey) {
        setDraftByPeer((prev) => ({ ...prev, [selectedPeerKey]: next }));
      }
    },
    [selectedPeerKey],
  );

  const replyAnchorMailId =
    anchorByPeer[selectedPeerKey] || detail?.defaultReplyMailId || "";
  const anchorBubble =
    detail?.messages.find((m) => m.id === replyAnchorMailId) ??
    detail?.messages[detail.messages.length - 1];
  const composerAccountId =
    accountByPeer[selectedPeerKey] ||
    anchorBubble?.accountId ||
    detail?.defaultAccountId ||
    p.defaultSendAccountId ||
    p.accounts[0]?.id ||
    "";

  const outboxActions = useChatOutboxActions({
    enabled: p.enabled,
    selectedPeerKey,
    mailStore: p.mailStore,
    toastStore: p.toastStore,
    reloadAllChat: p.reloadAllChat,
    restoreToCapsule: (body, accId, atts) => {
      setDraftByPeer((cur) => ({ ...cur, [selectedPeerKey]: body }));
      if (accId)
        setAccountByPeer((cur) => ({ ...cur, [selectedPeerKey]: accId }));
      if (atts.length > 0) media.mergePeerAttachments(selectedPeerKey, atts);
    },
  });

  const sendCapsuleReply = () => {
    const payload = buildCapsuleSendPayload({
      detail,
      anchorBubble,
      accountId: composerAccountId,
      composerText,
      ccInput,
      newTopicMode,
      newTopicSubject,
      attachments: media.capsuleAttachments,
      schedule: media.capsuleSchedule,
    });
    if (!payload) return false;
    p.sendMailWithUndo(payload);
    setComposerText("");
    setNewTopicMode(false);
    setNewTopicSubject("");
    setCcInput("");
    setCcOpen(false);
    setInlineAiOpen(false);
    media.clearPeerCapsuleExtras(selectedPeerKey);
    window.setTimeout(() => void p.reloadAllChat(), 140);
    return true;
  };

  return {
    composerText,
    setComposerText,
    replyAnchorMailId,
    anchorBubble,
    selectReplyAnchor: (mailId: string) => {
      if (!selectedPeerKey) return;
      setNewTopicMode(false);
      setAnchorByPeer((cur) => ({ ...cur, [selectedPeerKey]: mailId }));
    },
    composerAccountId,
    setComposerAccountId: (id: string) =>
      selectedPeerKey &&
      setAccountByPeer((cur) => ({ ...cur, [selectedPeerKey]: id })),
    newTopicMode,
    setNewTopicMode,
    newTopicSubject,
    setNewTopicSubject,
    ccOpen,
    setCcOpen,
    ccInput,
    setCcInput,
    inlineAiOpen,
    setInlineAiOpen,
    checkedQuestionIds,
    togglePendingQuestion: (q: ChatPendingQuestion, idx: number) => {
      const next = !checkedQuestionIds[q.id];
      setCheckedQuestionIds((cur) => ({ ...cur, [q.id]: next }));
      if (next && selectedPeerKey) {
        setDraftByPeer((cur) => ({
          ...cur,
          [selectedPeerKey]: appendQuestionAnswerStub(
            cur[selectedPeerKey] ?? "",
            q.text,
            idx,
          ),
        }));
      }
    },
    quoteReplyBubble: (bubble: ChatBubble) => {
      if (!selectedPeerKey) return;
      setNewTopicMode(false);
      setAnchorByPeer((cur) => ({ ...cur, [selectedPeerKey]: bubble.id }));
      setDraftByPeer((cur) => ({
        ...cur,
        [selectedPeerKey]: appendQuotedLine(
          cur[selectedPeerKey] ?? "",
          bubble.cleanParagraphs[0],
        ),
      }));
    },
    sendCapsuleReply,
    promoteToRichCompose: () => {
      if (!detail) return;
      promoteChatComposeDraft(
        p.composeStore,
        resolveChatComposeTargets(
          detail,
          anchorBubble,
          ccInput,
          newTopicMode,
          newTopicSubject,
        ),
        composerAccountId,
        composerText,
        media.capsuleAttachments,
        media.capsuleSchedule,
        newTopicMode ? undefined : anchorBubble?.id,
      );
      media.clearPeerCapsuleExtras(selectedPeerKey);
    },
    startGroupFromSuggestion: (sug: ChatGroupSuggestion) =>
      openSuggestedGroupCompose(p.composeStore, detail, sug),
    ...media,
    ...outboxActions,
  };
}
