import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isLocalCliEngine } from "../../state/agentTurnMerge";
import type { AgentSkillMeta } from "../../types/agent";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { AgentCopilotHeader } from "./AgentCopilotHeader";
import { AgentEngineSwitcher } from "./AgentEngineSwitcher";
import { AgentKnowledgeBanner } from "./AgentKnowledgeBanner";
import { AgentSetupGuideCard } from "./AgentSetupGuideCard";
import { AgentSkillBar } from "./AgentSkillBar";
import { AgentTurnList } from "./AgentTurnList";
import { OmniAiSingleMailSection } from "./OmniAiSingleMailSection";
import { AiResizeHandle, type AiResizeHandleProps } from "./AiResizeHandle";

const sendBtnStyle = { height: 28, padding: "0 12px", flexShrink: 0 };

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
  const isCli = isLocalCliEngine(activeEngine);
  const credMode = workspace.settings.agentCredentialMode || "reuse_local";
  const engineStatus = agentStore.activeEngineStatus;
  const isReady = Boolean(
    engineStatus?.installed && engineStatus?.authenticated,
  );
  const isRunning = Boolean(agentStore.runningTurn);

  const handleSelectSkill = (skill: AgentSkillMeta) => {
    setSelectedSkillId(skill.id);
    setPromptInput(`${skill.slash} `);
  };
  const handleSend = () => {
    const raw = promptInput.trim();
    if (!raw || isRunning || !isCli) return;
    let skillId = selectedSkillId;
    if (!skillId && raw.startsWith("/")) {
      const token = raw.slice(1).split(/\s+/)[0]?.toLowerCase();
      if (token) skillId = token;
    }
    void agentStore.sendTurn(raw, skillId);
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
        credMode={credMode}
        onNewSession={() => void agentStore.startNewSession()}
        onOpenSettings={() =>
          workspace.setOverlay({ type: "settings", tab: "ai" })
        }
        onClose={onClose}
      />

      <AgentEngineSwitcher
        activeEngine={activeEngine}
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
            probing={agentStore.probing}
            onStartLogin={() => void agentStore.startLogin(activeEngine)}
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
          >
            <AgentTurnList
              turns={agentStore.activeTurns}
              onOpenDraft={(id) => composeStore.openSavedDraft(id)}
              onFocusApproval={(id) => mcpStore.setFocusedApprovalId(id)}
            />
          </FadeScroll>
          <div className="ai-input-footer">
            <AgentSkillBar
              skills={agentStore.kbScan.skills}
              promptInput={promptInput}
              disabled={isRunning}
              onSelectSkill={handleSelectSkill}
            />
            <div className="ai-composer">
              <input
                type="text"
                value={promptInput}
                maxLength={16000}
                onChange={(e) => setPromptInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && !e.nativeEvent.isComposing) {
                    handleSend();
                  }
                }}
                placeholder={t("agentCopilot.inputPlaceholder")}
              />
              {isRunning ? (
                <button
                  type="button"
                  className="agent-interrupt-btn"
                  onClick={() => void agentStore.cancelActiveTurn()}
                >
                  {t("agentCopilot.interruptBtn")}
                </button>
              ) : (
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  style={sendBtnStyle}
                  disabled={!promptInput.trim()}
                  onClick={handleSend}
                >
                  {t("agentCopilot.sendBtn")}
                </button>
              )}
            </div>
            <div className="ai-footnote">{t("agentCopilot.guardFootnote")}</div>
          </div>
        </>
      )}
    </aside>
  );
}
