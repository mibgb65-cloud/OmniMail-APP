import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import {
  getSelectedEngineModel,
  isLocalCliEngine,
  resolvePreferredCliEngine,
} from "../../state/agentTurnMerge";
import type { AgentSkillMeta } from "../../types/agent";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { AgentComposerBox } from "./AgentComposerBox";
import { AgentCopilotHeader } from "./AgentCopilotHeader";
import { AgentEngineSwitcher } from "./AgentEngineSwitcher";
import { AgentKnowledgeBanner } from "./AgentKnowledgeBanner";
import { AgentSetupGuideCard } from "./AgentSetupGuideCard";
import { AgentTurnList } from "./AgentTurnList";
import { AiResizeHandle, type AiResizeHandleProps } from "./AiResizeHandle";
import { OmniAiSingleMailSection } from "./OmniAiSingleMailSection";
import { useAgentStreamScroll } from "./useAiChatScroll";

export function AgentCopilotPane({
  isDrawer,
  open,
  onClose,
  resize,
}: {
  isDrawer: boolean;
  open: boolean;
  onClose: () => void;
  resize: AiResizeHandleProps;
}) {
  const { t } = useI18n();
  const { workspace, agentStore, composeStore, mcpStore } = useApp();
  const [promptInput, setPromptInput] = useState("");
  const [selectedSkillId, setSelectedSkillId] = useState<string | undefined>();
  const activeEngine = agentStore.activeEngine;
  const preferredCli = resolvePreferredCliEngine(
    workspace.settings,
    agentStore.engines,
  );
  const isCli = isLocalCliEngine(activeEngine);
  const credMode = workspace.settings.agentCredentialMode || "reuse_local";
  const engineStatus = agentStore.activeEngineStatus;
  const isReady = Boolean(
    engineStatus?.installed && engineStatus?.authenticated,
  );
  const isRunning = Boolean(agentStore.runningTurn);
  const streamViewport = useAgentStreamScroll(
    agentStore.activeSessionId,
    agentStore.runningTurn?.turnId,
    agentStore.activeTurns.at(-1),
  );
  const sessions = isCli
    ? (agentStore.sessionsByEngine[activeEngine] ?? [])
    : [];

  const handleSelectSkill = (skill: AgentSkillMeta) => {
    setSelectedSkillId(skill.id);
    if (promptInput.trimStart().startsWith("/")) {
      const rest = promptInput.trimStart().replace(/^\/\S*\s*/, "");
      setPromptInput(rest);
    }
  };

  const handleSend = () => {
    if (isRunning || !isCli) return;
    const raw = promptInput.trim();
    if (/^\/(login|auth)(\s|$)/i.test(raw)) {
      setPromptInput("");
      setSelectedSkillId(undefined);
      void agentStore.startLogin(activeEngine);
      return;
    }
    let skillId = selectedSkillId;
    if (!skillId && raw.startsWith("/")) {
      const token = raw.slice(1).split(/\s+/)[0]?.toLowerCase();
      if (token) skillId = token;
    }
    const finalPrompt = raw || (skillId ? `/${skillId}` : "");
    if (!finalPrompt) return;
    void agentStore.sendTurn(finalPrompt, skillId);
    setPromptInput("");
    setSelectedSkillId(undefined);
  };

  return (
    <aside
      id="mail-ai-pane"
      className="panel-card ai-pane ai-slide-panel agent-copilot-pane"
      aria-label={t("agentCopilot.paneAria")}
    >
      <AiResizeHandle {...resize} />
      <AgentCopilotHeader
        isCli={isCli}
        isRunning={isRunning}
        credMode={credMode}
        sessions={sessions}
        activeSessionId={agentStore.activeSessionId}
        onSelectSession={(id) => void agentStore.selectSession(id)}
        onNewSession={() => void agentStore.startNewSession()}
        onOpenSettings={() =>
          workspace.setOverlay({ type: "settings", tab: "ai" })
        }
        onClose={onClose}
      />

      <AgentEngineSwitcher
        activeEngine={activeEngine}
        preferredCli={preferredCli}
        engines={agentStore.engines}
        onSelect={(eng) => void agentStore.setActiveEngine(eng)}
      />

      {!isCli ? (
        <OmniAiSingleMailSection isDrawer={isDrawer} open={open} />
      ) : !isReady ? (
        <FadeScroll
          className="ai-scroll"
          surface="--agent-pane-surface"
          label={t("agentCopilot.paneTitle")}
        >
          <AgentSetupGuideCard
            status={engineStatus}
            credentialMode={credMode}
            loggingIn={agentStore.loggingInEngine === activeEngine}
            loginAuthUrl={agentStore.loginAuthUrl}
            probing={agentStore.probing}
            wbAuthMode={workspace.settings.agentCodebuddyAuthMode ?? "internal"}
            wbEndpoint={workspace.settings.agentCodebuddyEndpoint ?? ""}
            onChangeWbAuth={agentStore.setCodebuddyAuthConfig}
            onStartLogin={() => void agentStore.startLogin(activeEngine)}
            onCancelLogin={() => void agentStore.cancelLogin(activeEngine)}
            onSwitchReuse={() =>
              void agentStore.setCredentialMode("reuse_local")
            }
            onReprobe={() => void agentStore.refreshProbe()}
          />
        </FadeScroll>
      ) : (
        <>
          <AgentKnowledgeBanner
            scan={agentStore.kbScan}
            onPick={() => void agentStore.pickKnowledgeDir()}
            onClear={() => void agentStore.clearKnowledgeDir()}
          />
          <FadeScroll
            className="ai-scroll"
            surface="--agent-pane-surface"
            label={t("agentCopilot.paneTitle")}
            viewportProps={streamViewport}
          >
            <AgentTurnList
              turns={agentStore.activeTurns}
              pendingPermissions={agentStore.pendingPermissions}
              onResolvePermission={(id, dec) =>
                void agentStore.resolvePermission(id, dec)
              }
              onOpenDraft={(id) => composeStore.openSavedDraft(id)}
              onFocusApproval={(id) => mcpStore.setFocusedApprovalId(id)}
              onQuickPrompt={(prompt, skillId) => {
                if (!isRunning) void agentStore.sendTurn(prompt, skillId);
              }}
            />
          </FadeScroll>
          <AgentComposerBox
            skills={agentStore.kbScan.skills}
            promptInput={promptInput}
            selectedSkillId={selectedSkillId}
            selectedModel={getSelectedEngineModel(
              workspace.settings,
              activeEngine,
            )}
            defaultModel={engineStatus?.defaultModel}
            models={engineStatus?.models}
            isRunning={isRunning}
            onChangePrompt={setPromptInput}
            onSelectSkill={handleSelectSkill}
            onClearSkill={() => setSelectedSkillId(undefined)}
            onChangeModel={(m) =>
              void agentStore.setEngineModel(activeEngine, m)
            }
            onSend={handleSend}
            onInterrupt={() => void agentStore.cancelActiveTurn()}
          />
        </>
      )}
    </aside>
  );
}
