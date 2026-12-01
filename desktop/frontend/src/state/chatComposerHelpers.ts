import type {
  ChatBubble,
  ChatConversationDetail,
  ChatGroupSuggestion,
} from "../types/chat";
import type { useComposeStore } from "./useComposeStore";

export function resolveChatComposeTargets(
  detail: ChatConversationDetail | null,
  anchorBubble: ChatBubble | undefined,
  ccInput: string,
  newTopicMode: boolean,
  newTopicSubject: string,
): { to: string[]; cc: string[]; subject: string } {
  if (!detail) return { to: [], cc: [], subject: "" };
  const to =
    detail.conversation.kind === "group"
      ? detail.participants
          .filter((p) => !p.isSelf && p.email)
          .map((p) => `${p.name} <${p.email}>`)
      : anchorBubble?.direction === "in" && anchorBubble.senderEmail
        ? [`${anchorBubble.senderName} <${anchorBubble.senderEmail}>`]
        : [
            `${detail.conversation.displayName} <${detail.conversation.primaryEmail}>`,
          ];
  const cc = ccInput
    .split(/[,;，]/)
    .map((s) => s.trim())
    .filter((s) => s.includes("@"));
  const baseSub =
    anchorBubble?.normalizedTopic ||
    detail.conversation.latestSubject ||
    detail.conversation.displayName;
  const subject = newTopicMode
    ? newTopicSubject.trim() || baseSub
    : `Re: ${baseSub.replace(/^Re:\s*/i, "")}`;
  return { to, cc, subject };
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
  replyToMailId?: string,
) {
  composeStore.openNewCompose(targets.to, targets.subject);
  window.setTimeout(() => {
    composeStore.updateDraft({
      accountId,
      body,
      cc: targets.cc,
      showCcBcc: targets.cc.length > 0,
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
  const line = `${idx + 1}. 针对「${questionText}」：`;
  return current.trim() ? `${current.trimEnd()}\n${line}` : line;
}
