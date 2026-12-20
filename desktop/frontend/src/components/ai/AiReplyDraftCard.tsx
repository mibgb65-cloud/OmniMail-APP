import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { DraftTarget, DraftTone } from "../../types/mailAi";
import type { AiMailInsight } from "../../types/workspace";
import {
  getLanguageLabel,
  isLanguage,
  languageCode,
  type SourceLanguage,
} from "../mail/translation/translationLanguages";

export function AiReplyDraftCard({
  insight,
  busy,
  source,
  foreignLanguage,
}: {
  insight: AiMailInsight | null;
  busy: boolean;
  source: SourceLanguage;
  foreignLanguage?: SourceLanguage;
}) {
  const { lang, isEn, t } = useI18n();
  const { composeStore, toastStore, requestAiAction } = useApp();
  const [choice, setChoice] = useState<DraftTarget>();
  const uiTarget: DraftTarget = isEn ? "en" : "zh-CN";
  const showDualLangs = Boolean(
    foreignLanguage &&
    (isEn ? foreignLanguage !== "en" : foreignLanguage !== "zh-CN"),
  );
  const cachedTarget = insight?.draftTargetLanguage || "original";
  const targetLanguage: DraftTarget = showDualLangs
    ? (choice ?? (cachedTarget === uiTarget ? cachedTarget : "original"))
    : "original";
  const draft =
    cachedTarget === targetLanguage ? (insight?.draftReply.trim() ?? "") : "";
  const generate = (label: string, tone: DraftTone) =>
    requestAiAction(label, {
      kind: "draft",
      sourceLanguage: source,
      targetLanguage,
      tone,
    });
  const existing = composeStore.quickReplyText.trimEnd();
  const insert = () => {
    composeStore.setQuickReplyText(
      existing ? existing + "\n\n" + draft : draft,
    );
    toastStore.pushToast({
      tone: "success",
      title: t("toasts.insertedQuickReplyTitle"),
      detail: t("toasts.insertedQuickReplyDetail"),
    });
  };
  const draftLang =
    foreignLanguage && isLanguage(insight?.draftLanguage)
      ? insight.draftLanguage
      : undefined;
  const isForeignDraft = Boolean(
    draftLang && (isEn ? draftLang !== "en" : !draftLang.startsWith("zh")),
  );
  const insertLabel =
    isForeignDraft && draftLang
      ? t("ai.insertLangDraft", { lang: getLanguageLabel(draftLang, lang) })
      : t("ai.insertReply");
  const headingLabel = t("ai.smartReplyDraft");
  const changeToneLabel = t("ai.changeTone");
  const generateDraftLabel = t("ai.generateReplyDraft");

  return (
    <section className="ai-card" aria-label={headingLabel}>
      {showDualLangs && foreignLanguage && (
        <div
          className="ai-draft-language"
          role="group"
          aria-label={t("ai.draftLanguageGroupAria")}
        >
          {(
            [
              [
                "original",
                t("ai.originalWithCode", {
                  code: languageCode(foreignLanguage),
                }),
              ],
              isEn ? ["en", t("ai.inEnglish")] : ["zh-CN", t("ai.inChinese")],
            ] satisfies ReadonlyArray<readonly [DraftTarget, string]>
          ).map(([value, label]) => (
            <Button
              variant="ghost"
              size="sm"
              key={value}
              disabled={busy}
              aria-pressed={targetLanguage === value}
              onClick={() => setChoice(value)}
            >
              {label}
            </Button>
          ))}
        </div>
      )}
      {draft ? (
        <>
          <p className="ai-card-text ai-draft-text">{draft}</p>
          <div className="row ai-draft-actions">
            <Button size="sm" disabled={busy} onClick={insert}>
              {existing ? t("ai.appendReply") : insertLabel}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={busy}
              onClick={() =>
                generate(
                  changeToneLabel,
                  insight?.draftTone === "formal" ? "friendly" : "formal",
                )
              }
            >
              {changeToneLabel}
            </Button>
          </div>
        </>
      ) : (
        <div>
          <Button
            variant="secondary"
            size="sm"
            disabled={busy}
            onClick={() => generate(generateDraftLabel, "formal")}
          >
            {generateDraftLabel}
          </Button>
        </div>
      )}
    </section>
  );
}
