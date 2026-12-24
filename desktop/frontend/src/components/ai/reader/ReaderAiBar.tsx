import { createPortal } from "react-dom";
import type { Ref } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import type { MailAiAction } from "../../../types/mailAi";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { ReaderTranslateButton } from "../../mail/translation/ReaderTranslateButton";
import type { SourceLanguage } from "../../mail/translation/translationLanguages";
import { Button } from "../../ui/button";
import { originalReplyAction, summaryAction } from "../aiAnalysisPrompt";
import { AnalysisMenu } from "./AnalysisMenu";
import { ReaderScheduleAction } from "./ReaderScheduleAction";

export type ReaderAction = Exclude<MailAiAction, { kind: "chat" }>;

export function ReaderAiBar({
  mail,
  source,
  selected,
  chatOpen,
  askRef,
  footerEnd,
  waiting,
  toggleChat,
  onSelect,
}: {
  mail: MailItem;
  source: SourceLanguage;
  selected?: ReaderAction["kind"];
  chatOpen: boolean;
  footerEnd?: HTMLDivElement | null;
  waiting?: boolean;
  askRef: Ref<HTMLButtonElement>;
  toggleChat: () => void;
  onSelect: (action: ReaderAction) => void;
}) {
  const { t } = useI18n();
  const { workspace, aiStore } = useApp();
  const { aiEnabled } = workspace.settings;
  const busy = aiStore.result.status === "processing";
  const tip = [
    t("ai.settingsTip"),
    workspace.settings.aiModel || workspace.settings.aiProvider,
  ].join(" · ");
  const settings = () => workspace.setOverlay({ type: "settings", tab: "ai" });
  const ask = (
    <div className="reader-ai-ask">
      <Tooltip placement="top" label={t("ai.chatTitle")} shortcut="Alt+A">
        <Button
          variant="plain"
          className="mail-question-restore"
          ref={askRef}
          aria-haspopup="dialog"
          aria-expanded={chatOpen}
          onClick={toggleChat}
        >
          <Icon name="omniAi" size={18} />
          <span>{t("ai.askAction")}</span>
          {waiting && <Icon name="clock" size={14} />}
        </Button>
      </Tooltip>
    </div>
  );
  return (
    <div className="reader-ai-bar" role="group" aria-label={t("ai.tools")}>
      <Tooltip label={tip}>
        <Button
          className="reader-ai-brand"
          variant="plain"
          aria-label={
            aiEnabled ? t("ai.settingsTip") : t("settings.aiEnableTitle")
          }
          onClick={settings}
        >
          <Icon name="omniAi" size={20} />
          <span>{aiEnabled ? "Omni AI" : t("settings.aiEnableTitle")}</span>
        </Button>
      </Tooltip>
      {aiEnabled && (
        <>
          <Button
            variant="plain"
            className="reader-ai-action"
            aria-expanded={selected === "summary"}
            disabled={busy && selected !== "summary"}
            onClick={() => onSelect(summaryAction(source))}
          >
            <Icon name="documentText" size={15} />
            <span>{t("ai.summaryAction")}</span>
          </Button>
          <Button
            variant="plain"
            className="reader-ai-action"
            aria-expanded={selected === "draft"}
            disabled={busy && selected !== "draft"}
            onClick={() => onSelect(originalReplyAction(source))}
          >
            <Icon name="pen" size={15} />
            <span>{t("ai.draftAction")}</span>
          </Button>
        </>
      )}
      <ReaderTranslateButton />
      <ReaderScheduleAction mail={mail} />
      {aiEnabled && (
        <>
          <AnalysisMenu busy={busy} onSelect={onSelect} />
          {footerEnd ? createPortal(ask, footerEnd) : ask}
        </>
      )}
    </div>
  );
}
