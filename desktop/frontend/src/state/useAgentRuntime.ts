import type { ChatViewMode } from "../types/chat";
import type { useAiStore } from "./useAiStore";
import { useAgentStore } from "./useAgentStore";
import { useAgentUiBridge } from "./useAgentUiBridge";
import type { useComposeStore } from "./useComposeStore";
import type { useMailStore } from "./useMailStore";
import { useMcpStore } from "./useMcpStore";
import type { useToasts } from "./useToasts";
import type { useWorkspaceStore } from "./useWorkspaceStore";

export function useAgentRuntime(params: {
  workspace: ReturnType<typeof useWorkspaceStore>;
  mailStore: ReturnType<typeof useMailStore>;
  composeStore: ReturnType<typeof useComposeStore>;
  aiStore: ReturnType<typeof useAiStore>;
  toastStore: ReturnType<typeof useToasts>;
  mailViewMode: ChatViewMode;
  setMailViewMode: (mode: ChatViewMode) => void;
}) {
  const { workspace, mailStore, composeStore, aiStore, toastStore } = params;
  const mcpStore = useMcpStore({
    activeProfileId: workspace.activeProfileId,
    applySettingsFromBackend: workspace.applySettingsFromBackend,
    openSavedDraft: composeStore.openSavedDraft,
    pushToast: toastStore.pushToast,
  });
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
    openMail: mailStore.openMail,
    openSavedDraft: composeStore.openSavedDraft,
  });
  const agentStore = useAgentStore({
    activeProfileId: workspace.activeProfileId,
    settings: workspace.settings,
    aiOpen: aiStore.aiOpen,
    applySettingsFromBackend: workspace.applySettingsFromBackend,
    pushToast: toastStore.pushToast,
    getWorkspaceSnapshot: agentBridge.getWorkspaceSnapshot,
  });
  return { mcpStore, agentStore, agentBridge };
}
