import type { composeInlineAi as zhComposeInlineAi } from "../zh/composeInlineAi.ts";

export const composeInlineAi = {
  aiDraftingHeaderPill: "Omni AI drafting…",
  stopGeneratingBtn: "Stop generating",
  inputLockedPill: "Input locked",
  sendPromptAria: "Submit writing instructions",
  thinkingStatus: "Preparing draft…",
  streamingCountStatus: "{count} characters generated",
  generatedCountBadge: "Generated · {count} chars",
  stoppedCountBadge: "Stopped · {count} characters saved",
  previewDraftPill: "AI Suggested Draft",
  previewSafeHint: "Your draft changes only when you apply the suggestion.",
  writingBodyStatus: "Writing message…",
  escToStopHint: "Press Esc to stop and keep the text so far",
  continueRefineHint: "Describe how to revise the draft",
  replaceCurrentBodyBtn: "Replace current body",
  appendToEndBtn: "Append to end",
  regenerateBtn: "Regenerate",
  editorReadonlyBanner:
    "The message is read-only until you apply a suggestion.",
  editorReadonlyPill: "Read-only while generating",
  footerSendLockedHint: "Review and send when the draft is ready",
  appendedAiBodyToast: "Appended AI content to draft body",
} satisfies typeof zhComposeInlineAi;
