import {
  DEFAULT_AGENT_SKILLS,
  MOCK_AGENT_ENGINES,
} from "../../services/agentMockData";
import type { SendAgentTurnResult } from "../../types/agent";

export function installResizeObserverStub() {
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
}

export function setNativeInputValue(
  el: HTMLInputElement | HTMLTextAreaElement,
  val: string,
) {
  const proto =
    el instanceof HTMLTextAreaElement
      ? HTMLTextAreaElement.prototype
      : HTMLInputElement.prototype;
  Object.getOwnPropertyDescriptor(proto, "value")?.set?.call(el, val);
  el.dispatchEvent(new Event("input", { bubbles: true }));
}

export const MOCK_KB_SCAN = {
  dir: "D:/Docs/报价库",
  name: "报价库",
  docCount: 12,
  mdCount: 8,
  pdfCount: 4,
  txtCount: 0,
  csvCount: 0,
  skills: DEFAULT_AGENT_SKILLS,
};

export const MOCK_RUNNING_TURN_RESULT: SendAgentTurnResult = {
  session: {
    id: "s1",
    engine: "codex",
    title: "报价",
    remoteSessionId: "r1",
    kbDir: "",
    createdAt: 1,
    updatedAt: 1,
  },
  userTurn: {
    id: "u1",
    sessionId: "s1",
    role: "user",
    skillId: "reply-with-kb",
    content: "/reply-with-kb 回复陈总",
    toolTraces: [],
    status: "completed",
    createdAt: 1,
  },
  assistantTurn: {
    id: "a1",
    sessionId: "s1",
    role: "assistant",
    content: "",
    reasoningText: "正在检索 SLA 条款…",
    toolTraces: [],
    status: "running",
    createdAt: 2,
  },
};

export { MOCK_AGENT_ENGINES };
