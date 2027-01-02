import { OpenAutomationRun } from "../../../../bindings/omnimail/services/agentservice";
import { RunMeta } from "../../ai/automation/RunMeta";
import type { AgentEngineId } from "../../../types/agent";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { agentApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { AiMarkdown } from "../../ai/AiMarkdown";
import { SettingDescription } from "../SettingDescription";
import { SettingsPage } from "../SettingsPage";
import { Button } from "../../ui/button";
import { localTimestamp, runState, type Run } from "./tasks";

export function RunResult({
  run,
  name,
  back,
}: {
  run: Run;
  name?: string;
  back: () => void;
}) {
  const { t, lang } = useI18n();
  const { agentStore, aiStore, workspace } = useApp();
  const [content, setContent] = useState<string>();
  const [error, setError] = useState("");

  const [opening, setOpening] = useState(false);
  const alive = useRef(false);
  useEffect(() => {
    alive.current = true;
    let stale = false;
    void agentApi
      .getSessionTurns(run.sessionId)
      .then((turns) => {
        if (stale) return;
        const turn = turns.find((item) => item.id === run.turnId);

        setContent(
          turn?.content ||
            turn?.errorMessage ||
            (turn || !run.turnId ? runState(run) : t("automation.deleted")),
        );
      })
      .catch((err) => {
        if (!stale) setError(parseBackendError(err).message);
      });
    return () => {
      stale = true;
      alive.current = false;
    };
  }, [run, t]);
  async function open() {
    if (agentStore.runningTurn || agentStore.maintaining) {
      setError(t("automation.busy"));
      return;
    }
    setOpening(true);
    let engine: AgentEngineId;
    let sessionId: string;
    try {
      const session = await OpenAutomationRun(
        workspace.activeProfileId,
        run.id,
        agentStore.activeEngine,
      );
      engine = session.engine as AgentEngineId;
      sessionId = session.id;
    } catch (err) {
      setError(parseBackendError(err).message);
      setOpening(false);
      return;
    }
    if (
      agentStore.activeEngine !== engine &&
      !(await agentStore.activateSessionEngine(engine))
    ) {
      setOpening(false);
      return;
    }
    const selected = await agentStore.selectSession(sessionId, engine);
    if (!alive.current) return;
    setOpening(false);
    if (!selected) return;
    agentStore.sessionLoad.retry();
    aiStore.setAiOpen(true);
    workspace.setOverlay({ type: "none" });
  }
  return (
    <SettingsPage
      title={t("automation.resultTitle")}
      onBack={back}
      busy={opening}
    >
      <section className="settings-card">
        <div className="settings-row settings-section-head">
          <SettingDescription
            section
            heading={name || run.subject || t("automation.unknownTask")}
            desc={[
              name && run.subject,
              localTimestamp(run.queuedAt, lang),
              runState(run),
            ]
              .filter(Boolean)
              .join(" · ")}
          />
          {content && (
            <Button
              variant="secondary"
              size="sm"
              disabled={opening}
              onClick={() => void open()}
            >
              {t("automation.open")}
            </Button>
          )}
        </div>
        <RunMeta run={run} />
        {error && (
          <div className="settings-form-error" role="alert">
            {error}
          </div>
        )}
        {content === undefined && !error && (
          <p role="status">{t("automation.loading")}</p>
        )}
        {content && <AiMarkdown text={content} />}
      </section>
    </SettingsPage>
  );
}
