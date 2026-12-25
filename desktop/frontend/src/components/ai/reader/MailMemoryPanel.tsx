import { useState } from "react";
import { MailMemoryPreview } from "./MailMemoryPreview";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { Button } from "../../ui/button";
import "./mail-memory.css";

export function MailMemoryPanel({
  mailId,
  question,
  onClose,
}: {
  mailId: string;
  question: string;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const { workspace, aiStore } = useApp();
  const { settings } = workspace;
  const [state, setState] = useState<"idle" | "confirm" | "clearing" | "error">(
    "idle",
  );
  const clear = async () => {
    setState("clearing");
    try {
      await aiStore.history.clearChat(mailId);
      if (aiStore.result.run?.action.kind === "chat") aiStore.dismissStatus();
      onClose();
    } catch {
      setState("error");
    }
  };
  return (
    <FadeScroll
      className="mail-question-history mail-memory selectable"
      surface="--bg-popover"
      label={t("ai.memoryPreview")}
    >
      <div className="mail-memory-actions">
        <Button
          size="sm"
          variant="ghost"
          onClick={() =>
            workspace.setOverlay({
              type: "settings",
              tab: "ai",
              aiSection: "memory",
            })
          }
        >
          {t("ai.memorySettings")}
        </Button>
        {state === "idle" && aiStore.getChats(mailId).length > 0 && (
          <Button
            size="sm"
            variant="dangerSoft"
            disabled={aiStore.result.status === "processing"}
            onClick={() => setState("confirm")}
          >
            {t("ai.clearChat")}
          </Button>
        )}
      </div>
      {state !== "idle" && (
        <div className="mail-memory-actions">
          <span role="alert">
            {t(
              state === "error" ? "ai.clearChatFailed" : "ai.confirmClearChat",
            )}
          </span>
          <Button
            size="sm"
            variant="secondary"
            disabled={state === "clearing"}
            onClick={() => setState("idle")}
          >
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            variant="destructive"
            disabled={state === "clearing"}
            onClick={() => void clear()}
          >
            {t("common.delete")}
          </Button>
        </div>
      )}
      {settings.aiPersonalMemory && (
        <details className="mail-memory-items">
          <summary>{t("settings.aiPersonalMemory")}</summary>
          <p>{settings.aiPersonalMemory}</p>
        </details>
      )}
      {settings.aiIncludeChatHistory ? (
        <MailMemoryPreview
          key={JSON.stringify([
            workspace.activeProfileId,
            mailId,
            question,
            aiStore.isSensitiveOverridden(mailId),
          ])}
          mailId={mailId}
          question={question}
        />
      ) : (
        <span>{t("ai.memoryDisabled")}</span>
      )}
    </FadeScroll>
  );
}
