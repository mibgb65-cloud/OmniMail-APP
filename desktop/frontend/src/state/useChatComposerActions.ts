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
  openSuggestedGroupCompose,
  promoteChatComposeDraft,
  resolveChatComposeTargets,
} from "./chatComposerHelpers";
import type { useComposeStore } from "./useComposeStore";
import type { FullSendPayload } from "./useSendMailAction";

interface ComposerActionsParams {
  selectedPeerKey: string;
  detail: ChatConversationDetail | null;
  accounts: EmailAccount[];
  defaultSendAccountId: string;
  composeStore: ReturnType<typeof useComposeStore>;
  sendMailWithUndo: (payload: FullSendPayload) => void;
  reloadAllChat: () => Promise<void>;
}

export function useChatComposerActions({
  selectedPeerKey,
  detail,
  accounts,
  defaultSendAccountId,
  composeStore,
  sendMailWithUndo,
  reloadAllChat,
}: ComposerActionsParams) {
  const [draftByPeer, setDraftByPeer] = useState<Record<string, string>>({});
  const [anchorByPeer, setAnchorByPeer] = useState<Record<string, string>>({});
  const [accountByPeer, setAccountByPeer] = useState<Record<string, string>>(
    {},
  );
  const [newTopicMode, setNewTopicMode] = useState(false);
  const [newTopicSubject, setNewTopicSubject] = useState("");
  const [ccOpen, setCcOpen] = useState(false);
  const [ccInput, setCcInput] = useState("");
  const [checkedQuestionIds, setCheckedQuestionIds] = useState<
    Record<string, boolean>
  >({});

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
  const anchorBubble: ChatBubble | undefined =
    detail?.messages.find((m) => m.id === replyAnchorMailId) ??
    detail?.messages[detail.messages.length - 1];
  const composerAccountId =
    accountByPeer[selectedPeerKey] ||
    anchorBubble?.accountId ||
    detail?.defaultAccountId ||
    defaultSendAccountId ||
    accounts[0]?.id ||
    "";

  const quoteReplyBubble = useCallback(
    (bubble: ChatBubble) => {
      if (!selectedPeerKey) return;
      setNewTopicMode(false);
      setAnchorByPeer((prev) => ({ ...prev, [selectedPeerKey]: bubble.id }));
      setDraftByPeer((p) => ({
        ...p,
        [selectedPeerKey]: appendQuotedLine(
          p[selectedPeerKey] ?? "",
          bubble.cleanParagraphs[0],
        ),
      }));
    },
    [selectedPeerKey],
  );

  const togglePendingQuestion = useCallback(
    (q: ChatPendingQuestion, idx: number) => {
      const next = !checkedQuestionIds[q.id];
      setCheckedQuestionIds((prev) => ({ ...prev, [q.id]: next }));
      if (next && selectedPeerKey) {
        setDraftByPeer((p) => ({
          ...p,
          [selectedPeerKey]: appendQuestionAnswerStub(
            p[selectedPeerKey] ?? "",
            q.text,
            idx,
          ),
        }));
      }
    },
    [checkedQuestionIds, selectedPeerKey],
  );

  const sendCapsuleReply = useCallback(() => {
    const body = composerText.trim();
    const t = resolveChatComposeTargets(
      detail,
      anchorBubble,
      ccInput,
      newTopicMode,
      newTopicSubject,
    );
    if (!detail || !body || t.to.length === 0) return false;
    sendMailWithUndo({
      accountId: composerAccountId,
      to: t.to,
      cc: t.cc.length > 0 ? t.cc : undefined,
      subject: t.subject,
      body,
      replyToMailId: newTopicMode ? undefined : anchorBubble?.id,
    });
    setComposerText("");
    setNewTopicMode(false);
    setNewTopicSubject("");
    setCcInput("");
    setCcOpen(false);
    window.setTimeout(() => void reloadAllChat(), 140);
    return true;
  }, [
    anchorBubble,
    ccInput,
    composerAccountId,
    composerText,
    detail,
    newTopicMode,
    newTopicSubject,
    reloadAllChat,
    sendMailWithUndo,
    setComposerText,
  ]);

  const promoteToRichCompose = () => {
    if (!detail) return;
    const t = resolveChatComposeTargets(
      detail,
      anchorBubble,
      ccInput,
      newTopicMode,
      newTopicSubject,
    );
    promoteChatComposeDraft(
      composeStore,
      t,
      composerAccountId,
      composerText,
      newTopicMode ? undefined : anchorBubble?.id,
    );
  };

  return {
    composerText,
    setComposerText,
    replyAnchorMailId,
    anchorBubble,
    selectReplyAnchor: (mailId: string) => {
      if (!selectedPeerKey) return;
      setNewTopicMode(false);
      setAnchorByPeer((p) => ({ ...p, [selectedPeerKey]: mailId }));
    },
    composerAccountId,
    setComposerAccountId: (id: string) =>
      selectedPeerKey &&
      setAccountByPeer((p) => ({ ...p, [selectedPeerKey]: id })),
    newTopicMode,
    setNewTopicMode,
    newTopicSubject,
    setNewTopicSubject,
    ccOpen,
    setCcOpen,
    ccInput,
    setCcInput,
    checkedQuestionIds,
    togglePendingQuestion,
    quoteReplyBubble,
    sendCapsuleReply,
    promoteToRichCompose,
    startGroupFromSuggestion: (sug: ChatGroupSuggestion) =>
      openSuggestedGroupCompose(composeStore, detail, sug),
  };
}
