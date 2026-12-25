import type { chatMemory as zhChatMemory } from "../zh/chatMemory.ts";

export const chatMemory = {
  memoryNotes: "What you said in this conversation",
  memoryDecision: "Decision",
  memoryConstraint: "Requirement",
  memoryPending: "Open question",
  memoryTurn: "Exchange {turn}",
  memoryUpdate: "Exchange {turn} updates exchange {previous}",
  memoryFallback:
    "The last reply used local history because memory processing was unavailable.",
  memory: "Memory",
  memoryPreview: "Memory available for this question",
  memorySummary: "Omni AI summary · first {count} exchanges",
  memoryLastRecall: "Excerpts from the last semantic search",
  memorySemanticHint:
    "This preview stays on your device. When you send, Omni AI searches earlier exchanges by meaning.",
  memoryRecent: "Recent exchanges",
  memoryHighlights: "Earlier highlights",
  memoryRelated: "Local matches",
  memoryEmpty: "No exchanges match your current sharing choices.",
  memoryDisabled: "Chat history sharing is off.",
  memoryLoading: "Loading memory…",
  memoryFailed: "Could not load chat memory. Try again.",
  memorySettings: "Manage memory",
  previousChats: "Show earlier exchanges ({count} left)",
  clearChat: "Clear this chat",
  confirmClearChat:
    "Clear this email’s Q&A and related memories? Omni AI will stop tasks using them and cancel their pending send requests. This can’t be undone.",
  clearChatFailed: "Could not clear this chat. Try again later.",
  memoryQuestion: "Q",
  memoryAnswer: "A",
} satisfies typeof zhChatMemory;
