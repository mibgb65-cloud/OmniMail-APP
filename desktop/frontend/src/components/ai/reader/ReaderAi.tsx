import { useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { resolveMailSensitiveBlock } from "../../../state/sensitiveGuardState";
import type { MailItem } from "../../../types/mail";
import { useTranslation } from "../../mail/translation/TranslationContext";
import { isLanguage } from "../../mail/translation/translationLanguages";
import { hasUsableSummary } from "../autoMailSummary";
import { useAiMailOnOpen } from "../useAiMailOnOpen";
import { ReaderAiBar, type ReaderAction } from "./ReaderAiBar";
import { ReaderAiResult } from "./ReaderAiResult";
import { MailQuestion } from "./MailQuestion";
import { useMailQuestion } from "./useMailQuestion";

export function ReaderAi({
  mail,
  layer,
  footerEnd,
  followSummary,
  onFollowSummary,
}: {
  mail: MailItem;
  footerEnd?: HTMLDivElement | null;
  layer: HTMLDivElement | null;
  followSummary: boolean;
  onFollowSummary: (value: boolean) => void;
}) {
  const { workspace, aiStore, requestAiAction } = useApp();
  const { lang, isEn, t } = useI18n();
  const translation = useTranslation();
  const { aiEnabled, aiAutoSummarizeOnOpen } = workspace.settings;
  const insight = aiStore.getInsight(mail);
  const ui = isEn ? "en" : "zh-CN";
  const stored = insight?.sourceLanguage ?? "";
  const source =
    translation.confirmedSource !== "auto"
      ? translation.confirmedSource
      : isLanguage(stored)
        ? stored
        : "auto";
  const detected = source === "auto" ? translation.language : source;
  const foreign =
    detected !== "auto" &&
    (isEn ? detected !== "en" : !detected.startsWith("zh"));
  const block = resolveMailSensitiveBlock(mail, aiStore.sensitiveBlocks, lang);
  const blocked = aiStore.isSensitiveBlocked(mail);
  const [selection, setSelection] = useState<ReaderAction>();
  const auto = !selection && followSummary && aiAutoSummarizeOnOpen && !blocked;
  const selected = selection?.kind ?? (auto ? "summary" : undefined);
  const askRef = useRef<HTMLButtonElement>(null);
  const chat = useMailQuestion(mail.id, askRef);
  useAiMailOnOpen(auto, blocked);
  const close = () => {
    if (aiStore.result.run?.action.kind !== "chat")
      aiStore.stopGeneration(mail.id);
    onFollowSummary(false);
    setSelection(undefined);
  };
  const select = (action: ReaderAction) => {
    if (action.kind === selected && action.kind !== "analysis") {
      close();
      return;
    }
    setSelection(action);
    onFollowSummary(
      action.kind === "summary" && aiAutoSummarizeOnOpen && !blocked,
    );
    if (blocked) return;
    if (action.kind === "summary") {
      if (!hasUsableSummary(insight, ui))
        requestAiAction(t("ai.summarizeEmail"), action);
    } else if (action.kind === "analysis")
      requestAiAction(action.label, action);
  };
  return (
    <div className="reader-ai">
      <ReaderAiBar
        mail={mail}
        source={source}
        selected={selected}
        onSelect={select}
        askRef={askRef}
        footerEnd={footerEnd}
        waiting={chat.waiting}
        chatOpen={chat.mode === "open"}
        toggleChat={chat.toggle}
      />
      {aiEnabled && selected && (
        <ReaderAiResult
          mail={mail}
          selected={selected}
          selection={selection}
          insight={insight}
          source={source}
          foreignLanguage={foreign ? detected : undefined}
          onClose={close}
          block={blocked ? block : null}
        />
      )}
      {layer &&
        aiEnabled &&
        chat.mode !== "closed" &&
        createPortal(
          <MailQuestion
            mail={mail}
            chat={chat}
            foreign={foreign}
            block={blocked ? block : null}
          />,
          layer,
        )}
    </div>
  );
}
