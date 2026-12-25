import type { composeInlineAi as zhComposeInlineAi } from "../zh/composeInlineAi.ts";

export const composeInlineAi = {
  stopGeneratingBtn: "Stop generating",
  sendPromptAria: "Generate draft from instructions",
  thinkingStatus: "Preparing draft…",
  streamingCountStatus: "{count} characters generated",
  stoppedStatus: "Stopped · Draft preview",
  previewDraftPill: "Draft preview",
  escToStopHint: "Press Esc to stop and keep the text so far",
  continueRefineHint: "What should I change?",
  replaceCurrentBodyBtn: "Replace body",
  appendToEndBtn: "Append to end",
  regenerateBtn: "Regenerate",
  editorReadonlyBanner:
    "The message is read-only until you apply a suggestion.",
  editorReadonlyPill: "Read-only while generating",
  footerSendLockedHint: "Send when the draft is ready",
  appendedAiBodyToast: "Appended AI content to draft body",
} satisfies typeof zhComposeInlineAi;
