import { getCurrentLanguage, t as translate } from "../i18n";
import type {
  ChatBubble,
  ChatConversationDetail,
  ChatGroupSuggestion,
} from "../types/chat";
import type { ComposeDraftState } from "../types/settings";
import {
  formatRecipientDisplay,
  validateRecipientTokens,
} from "../utils/replyTarget";
import type { CapsuleScheduleItem } from "./useChatCapsuleMedia";
import type { useComposeStore } from "./useComposeStore";
import type { FullSendPayload } from "./useSendMailAction";

export function resolveChatComposeTargets(
  detail: ChatConversationDetail | null,
  anchorBubble: ChatBubble | undefined,
  ccInput: string,
  newTopicMode: boolean,
  newTopicSubject: string,
): { to: string[]; cc: string[]; subject: string } {
  if (!detail) return { to: [], cc: [], subject: "" };
  const rawTo =
    detail.conversation.kind === "group"
      ? detail.participants
          .filter((p) => !p.isSelf && p.email)
          .map((p) => formatRecipientDisplay(p.name, p.email))
          .filter(Boolean)
      : anchorBubble?.direction === "in" && anchorBubble.senderEmail
        ? [
            formatRecipientDisplay(
              anchorBubble.senderName,
              anchorBubble.senderEmail,
            ),
          ].filter(Boolean)
        : [
            formatRecipientDisplay(
              detail.conversation.displayName,
              detail.conversation.primaryEmail,
            ),
          ].filter(Boolean);
  const to = validateRecipientTokens(rawTo).valid;
  const cc = validateRecipientTokens(ccInput.replace(/，/g, ",")).valid;
  const baseSub =
    anchorBubble?.normalizedTopic ||
    detail.conversation.latestSubject ||
    detail.conversation.displayName;
  const subject = newTopicMode
    ? newTopicSubject.trim() || baseSub
    : `Re: ${baseSub.replace(/^Re:\s*/i, "")}`;
  return { to, cc, subject };
}

export function buildCapsuleSendPayload(params: {
  detail: ChatConversationDetail | null;
  anchorBubble: ChatBubble | undefined;
  accountId: string;
  composerText: string;
  ccInput: string;
  newTopicMode: boolean;
  newTopicSubject: string;
  attachments: ComposeDraftState["attachments"];
  schedule: CapsuleScheduleItem | null;
}): FullSendPayload | null {
  const { attachments, schedule } = params;
  const body =
    params.composerText.trim() ||
    (attachments.length > 0
      ? translate("chat.attachmentOnlyFallbackBody", {
          count: attachments.length,
        })
      : "");
  const targets = resolveChatComposeTargets(
    params.detail,
    params.anchorBubble,
    params.ccInput,
    params.newTopicMode,
    params.newTopicSubject,
  );
  if (!params.detail || !body || targets.to.length === 0) return null;
  const replyId = params.newTopicMode ? undefined : params.anchorBubble?.id;
  const needsFullDraft = attachments.length > 0 || Boolean(schedule);
  return {
    accountId: params.accountId,
    to: targets.to,
    cc: targets.cc.length > 0 ? targets.cc : undefined,
    subject: targets.subject,
    body,
    scheduledAt: schedule?.text,
    attachments: attachments.length > 0 ? attachments : undefined,
    replyToMailId: replyId,
    draft: needsFullDraft
      ? {
          id: `draft-chat-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
          mode: replyId ? "reply" : "new",
          minimized: false,
          accountId: params.accountId,
          lockedAccount: false,
          unlockIdentity: true,
          to: targets.to,
          cc: targets.cc,
          bcc: [],
          showCcBcc: targets.cc.length > 0,
          subject: targets.subject,
          body,
          attachments,
          savedAt: new Date().toTimeString().slice(0, 5),
          scheduledAt: schedule?.text,
          scheduledAtUnixMs: schedule?.unixMs,
          replyToMailId: replyId,
        }
      : undefined,
  };
}

export function openSuggestedGroupCompose(
  composeStore: ReturnType<typeof useComposeStore>,
  detail: ChatConversationDetail | null,
  sug: ChatGroupSuggestion,
) {
  if (!detail) return;
  const to = [
    `${detail.conversation.displayName} <${detail.conversation.primaryEmail}>`,
    ...sug.members.map((m) => `${m.name} <${m.email}>`),
  ];
  composeStore.openNewCompose(to, sug.subjectHint || sug.title);
}

export function promoteChatComposeDraft(
  composeStore: ReturnType<typeof useComposeStore>,
  targets: { to: string[]; cc: string[]; subject: string },
  accountId: string,
  body: string,
  attachments: ComposeDraftState["attachments"],
  schedule: CapsuleScheduleItem | null,
  replyToMailId?: string,
) {
  composeStore.openNewCompose(targets.to, targets.subject);
  window.setTimeout(() => {
    composeStore.updateDraft({
      accountId,
      body,
      cc: targets.cc,
      showCcBcc: targets.cc.length > 0,
      attachments,
      scheduledAt: schedule?.text,
      scheduledAtUnixMs: schedule?.unixMs,
      replyToMailId,
    });
  }, 40);
}

export function appendQuotedLine(current: string, quote?: string): string {
  const clean = quote?.trim();
  if (!clean) return current;
  const prefix = current.trim() ? `${current.trimEnd()}\n` : "";
  return `${prefix}> ${clean}\n`;
}

export function appendQuestionAnswerStub(
  current: string,
  questionText: string,
  idx: number,
): string {
  if (current.includes(questionText)) return current;
  const line =
    getCurrentLanguage() === "en-US"
      ? `${idx + 1}. Re: "${questionText}": `
      : `${idx + 1}. 关于“${questionText}”：`;
  return current.trim() ? `${current.trimEnd()}\n${line}` : line;
}
