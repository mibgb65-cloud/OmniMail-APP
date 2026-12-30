import { useWindowSource } from "../components/ai/references/useWindowSource";
import { referenceSnapshot } from "../components/ai/references/targets";
import { useAgentReferences } from "./useAgentReferences";
import { useAgentMailNavigation } from "./useAgentMailNavigation";
import type { ViewportMode } from "./useViewportMode";
import type { ChatViewMode } from "../types/chat";
import type { useAiStore } from "./useAiStore";
import { useAgentStore } from "./useAgentStore";
import { useAgentUiBridge } from "./useAgentUiBridge";
import type { useComposeStore } from "./useComposeStore";
import type { useMailStore } from "./useMailStore";
import { useMcpStore } from "./useMcpStore";
import type { useToasts } from "./useToasts";
import type { useWorkspaceStore } from "./useWorkspaceStore";

export interface AgentRuntimeParams {
  viewport: ViewportMode;
  workspace: ReturnType<typeof useWorkspaceStore>;
  mailStore: ReturnType<typeof useMailStore>;
  composeStore: ReturnType<typeof useComposeStore>;
  aiStore: ReturnType<typeof useAiStore>;
  toastStore: ReturnType<typeof useToasts>;
  mailViewMode: ChatViewMode;
  setMailViewMode: (mode: ChatViewMode) => void;
}

export function useAgentRuntime(params: AgentRuntimeParams) {
  const { workspace, mailStore, composeStore, toastStore, aiStore } = params;
  const locked = Boolean(workspace.activeProfile?.locked);
  const mcpStore = useMcpStore({
    activeProfileId: workspace.activeProfileId,
    applySettingsFromBackend: workspace.applySettingsFromBackend,
    openSavedDraft: composeStore.openSavedDraft,
    pushToast: toastStore.pushToast,
  });
  const navigation = useAgentMailNavigation(params);
  const agentBridge = useAgentUiBridge({
    activeProfileId: workspace.activeProfileId,
    screen: workspace.screen,
    setScreen: workspace.setScreen,
    mailViewMode: params.mailViewMode,
    setMailViewMode: params.setMailViewMode,
    activeFolder: mailStore.activeFolder,
    selectedMailId: mailStore.selectedMail?.id,
    selectFolder: mailStore.selectFolder,
    setSearchQuery: mailStore.setSearchQuery,
    ...navigation,
    openSavedDraft: composeStore.openSavedDraft,
  });
  const screen =
    workspace.screen === "mail" && params.mailViewMode === "chat"
      ? "chat"
      : workspace.screen;
  const windowSource = useWindowSource(
    workspace.activeProfileId,
    screen,
    locked,
  );
  const getTarget = () => {
    const draft = composeStore.draft;
    if (draft?.id && !draft.minimized)
      return {
        profileId: workspace.activeProfileId,
        screen: "drafts",
        references: [{ kind: "draft", id: draft.id }],
      };
    const live = agentBridge.getWorkspaceSnapshot();
    if (!windowSource.current) return live;
    const target = referenceSnapshot(live, [windowSource.current]);
    return {
      ...target,
      selectedCalendarDate: live.selectedCalendarDate,
      selectedPeerEmail: live.selectedPeerEmail,
    };
  };
  const agentStore = useAgentStore({
    aiOpen: aiStore.aiOpen && !locked,
    // 重新解锁同一工作空间时也要重新读取进度，避免沿用锁定前的临时正文。
    activeProfileId: locked ? "" : workspace.activeProfileId,
    settings: workspace.settings,
    applySettingsFromBackend: workspace.applySettingsFromBackend,
    pushToast: toastStore.pushToast,
    getWorkspaceSnapshot: getTarget,
  });
  const references = useAgentReferences({
    profile: workspace.activeProfileId,
    engine: agentStore.activeEngine,
    session: agentStore.activeSessionId,
    locked,
    snapshot: getTarget,
    open: () => aiStore.setAiOpen(true),
    onLimit: (title) => toastStore.pushToast({ tone: "warning", title }),
  });
  return {
    mcpStore,
    agentStore: { ...agentStore, references, windowSource },
    agentBridge: { ...agentBridge, openMail: navigation.openMail },
  };
}
