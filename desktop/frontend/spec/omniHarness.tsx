import { act, createContext, useState } from "react";
import { vi } from "vitest";
import { useAgentStore } from "../src/state/useAgentStore";
import { useAgentReferences } from "../src/state/useAgentReferences";
import { AgentCopilotPane } from "../src/components/ai/AgentCopilotPane";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import type { AppSettings } from "../src/types/settings";
import { MOCK_RUNNING_TURN_RESULT as pair } from "../src/components/ai/agentCopilotTestFixture";

export const pending = {
  ...pair.assistantTurn,
  reasoningText: "",
  status: "waiting_permission",
  progress: {
    omni: {
      seq: 4,
      mode: "tools",
      calls: 1,
      tools: 2,
      waiting: {
        kind: "find_free_slots",
        detail: "仅共享忙闲",
        expiresAt: Date.now() + 30000,
      },
    },
  },
};

export const ctx = createContext<unknown>(null);
export const button = (name: string) =>
  [...document.querySelectorAll("button")].find(
    (b) => b.textContent?.trim() === name,
  )!;
export const click = async (name: string) =>
  act(async () => button(name).click());
export const prompt = () =>
  document.querySelector<HTMLTextAreaElement>(".ai-composer textarea")!;
export const send = async () =>
  act(async () =>
    document
      .querySelector<HTMLButtonElement>(".ai-composer .btn-primary")!
      .click(),
  );
export const openReferences = () =>
  act(async () => {
    document
      .querySelector<HTMLButtonElement>(".agent-reference-choose")!
      .click();
  });
const snapshot = () => ({
  profileId: "work",
  screen: "mail",
  selectedMailId: "m1",
});
const mail = { kind: "mail", id: "m2", accountId: "a", label: "第二封" };
export function Harness() {
  const [settings, patch] = useState<AppSettings>({
    ...INITIAL_SETTINGS,
    aiEnabled: true,
    aiModel: "fixture",
    aiIncludeChatHistory: true,
    agentActiveEngine: "omni",
  });
  const store = useAgentStore({
    activeProfileId: "work",
    settings,
    aiOpen: true,
    applySettingsFromBackend: (p) => patch((s) => ({ ...s, ...p })),
    pushToast: vi.fn(),
    getWorkspaceSnapshot: snapshot,
  });
  const references = useAgentReferences({
    profile: "work",
    engine: store.activeEngine,
    session: store.activeSessionId,
    locked: false,
    snapshot,
    open: vi.fn(),
    onLimit: vi.fn(),
  });
  const workspace = {
    screen: "mail",
    activeProfileId: "work",
    settings,
    setOverlay: vi.fn(),
  };
  return (
    <ctx.Provider
      value={{
        workspace,
        agentStore: { ...store, references },
        mailStore: { selectedMail: { id: "m1", subject: "第一封" } },
        composeStore: {},
        mcpStore: {},
        toastStore: { pushToast: vi.fn() },
      }}
    >
      <button onClick={() => references.transfer("请核对时间", mail)}>
        转交
      </button>
      <button
        onClick={() => references.add({ ...mail, id: "m1", label: "第一封" })}
      >
        选一
      </button>
      <AgentCopilotPane
        onClose={vi.fn()}
        resize={{
          min: 280,
          max: 640,
          width: 320,
          onResize: vi.fn(),
          onDragging: vi.fn(),
        }}
      />
    </ctx.Provider>
  );
}
