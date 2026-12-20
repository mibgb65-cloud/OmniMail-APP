import { useRuleDraft, type EditorProps } from "../folders/useRuleDraft";
import { RuleTarget } from "../folders/RuleTarget";
import { CreateFolderModal } from "../folders/CreateFolderModal";
import { Input } from "../ui/input";
import { useState } from "react";
import { useI18n } from "../../i18n";
import {
  parseBackendError,
  ruleApi,
  type RulePreviewResult,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";

import { Checkbox } from "../common/Checkbox";
import { RuleAccountSelect } from "../folders/RuleAccountSelect";
import { CustomSelect } from "../common/CustomSelect";
import { ModalShell } from "../common/ModalShell";

import {
  RuleEditorFooter,
  RuleFieldRow,
  RulePreviewCard,
} from "./RuleEditorFooter";
import {
  getActionTypeOptions,
  getConditionFieldOptions,
} from "./ruleEditorMeta";

export function RuleEditorModal(props: EditorProps) {
  const { workspace, toastStore, mailStore } = useApp();
  const { lang, t } = useI18n();
  const { fields, update, existing, draft, valid, warning } =
    useRuleDraft(props);
  const [preview, setPreview] = useState<{
    key: string;
    data: RulePreviewResult;
  }>();
  const [adding, setAdding] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const key = JSON.stringify(fields);
  const valueLabel =
    fields.conditionField === "sender_email"
      ? t("folders.address")
      : fields.conditionField === "sender_domain"
        ? t("folders.domainValue")
        : t("overlays.ruleCondValLabel");
  const close = () =>
    workspace.setOverlay(
      props.seed ? { type: "none" } : { type: "settings", tab: "rules" },
    );
  const change = (patch: Partial<typeof fields>) => {
    setError("");
    update(patch);
  };
  async function submit(kind: "save" | "delete" | "preview") {
    if (busy) return;
    setError("");
    setBusy(true);
    try {
      if (kind === "preview") {
        setPreview({
          key,
          data: await ruleApi.previewRule(draft, mailStore.mails),
        });
        return;
      }
      if (kind === "delete" && existing) {
        await workspace.deleteRule(existing.id);
      } else {
        const saved = await workspace.upsertRule(draft);
        if (!saved) return;
        toastStore.pushToast({
          tone: "success",
          title: t("folders.saved", { name: draft.name }),
        });
      }
      close();
    } catch (e) {
      setError(parseBackendError(e).message);
    } finally {
      setBusy(false);
    }
  }
  if (adding)
    return (
      <CreateFolderModal
        accountId={fields.accountScope}
        onCancel={() => setAdding(false)}
        onCreated={(folder) => {
          change({ actionTarget: folder.id });
          setAdding(false);
        }}
      />
    );

  return (
    <ModalShell
      heading={
        existing
          ? t("overlays.ruleEditHeading")
          : props.seed
            ? t("folders.quickTitle")
            : t("overlays.ruleNewHeading")
      }
      subtitle={
        fields.actionType === "move" ? t("folders.ruleHint") : undefined
      }
      maxWidth={560}
      onClose={() => {
        if (!busy) close();
      }}
      footer={
        <RuleEditorFooter
          hasExisting={Boolean(existing)}
          busy={busy}
          canPreview={valid && !busy}
          canSave={Boolean(valid && !busy && fields.name.trim())}
          onDelete={() => void submit("delete")}
          onPreview={() => void submit("preview")}
          onCancel={close}
          onSave={() => void submit("save")}
        />
      }
    >
      <RuleFieldRow label={t("overlays.ruleNameLabel")}>
        <Input
          aria-label={t("overlays.ruleNameLabel")}
          value={fields.name}
          onChange={(e) => change({ name: e.target.value })}
          placeholder={t("overlays.ruleNamePlaceholder")}
        />
      </RuleFieldRow>
      <RuleAccountSelect
        value={fields.accountScope}
        onChange={(accountScope) => change({ accountScope })}
      />
      <div className="filing-controls">
        <RuleFieldRow label={t("folders.scope")}>
          <CustomSelect
            fullWidth
            value={fields.conditionField}
            options={getConditionFieldOptions(lang)}
            ariaLabel={t("overlays.ruleCondFieldAria")}
            onChange={(conditionField) => change({ conditionField })}
          />
        </RuleFieldRow>
        <RuleFieldRow label={valueLabel}>
          <Input
            aria-label={valueLabel}
            value={fields.conditionValue}
            onChange={(e) => change({ conditionValue: e.target.value })}
            placeholder={
              fields.conditionField === "sender_email"
                ? "name@example.com"
                : fields.conditionField === "sender_domain"
                  ? "example.com"
                  : t("overlays.ruleCondValPlaceholder")
            }
          />
        </RuleFieldRow>
      </div>
      <div className="filing-controls">
        <RuleFieldRow label={t("folders.action")}>
          <CustomSelect
            fullWidth
            value={fields.actionType}
            options={getActionTypeOptions(lang)}
            ariaLabel={t("overlays.ruleActionAria")}
            onChange={(actionType) => change({ actionType })}
          />
        </RuleFieldRow>
        <RuleTarget
          action={fields.actionType}
          accountId={fields.accountScope}
          value={fields.actionTarget}
          onChange={(actionTarget) => change({ actionTarget })}
          onCreate={() => setAdding(true)}
        />
      </div>
      <Checkbox
        checked={fields.stopMatching}
        onChange={(stopMatching) => change({ stopMatching })}
        ariaLabel={t("overlays.ruleStopMatchingAria")}
      >
        {t("overlays.ruleStopMatchingLabel")}
      </Checkbox>
      {(warning || error) && (
        <div role="alert" className="filing-error">
          {warning || error}
        </div>
      )}
      {preview?.key === key && <RulePreviewCard preview={preview.data} />}
    </ModalShell>
  );
}
