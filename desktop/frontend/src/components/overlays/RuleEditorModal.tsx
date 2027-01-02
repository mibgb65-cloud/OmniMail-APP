import { useRuleDraft, type EditorProps } from "../folders/useRuleDraft";
import { RuleActions } from "../folders/RuleActions";
import { ConditionTree } from "../conditions/ConditionTree";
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

import { ModalShell } from "../common/ModalShell";

import {
  RuleEditorFooter,
  RuleFieldRow,
  RulePreviewCard,
} from "./RuleEditorFooter";

export function RuleEditorModal(props: EditorProps) {
  const { workspace, toastStore, mailStore } = useApp();
  const { t } = useI18n();
  const { fields, update, existing, draft, valid, warning } =
    useRuleDraft(props);
  const [preview, setPreview] = useState<{
    key: string;
    data: RulePreviewResult;
  }>();
  const [adding, setAdding] = useState<number>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const key = JSON.stringify(fields);
  const close = () =>
    workspace.setOverlay(
      props.seed ? { type: "none" } : { type: "settings", tab: "rules" },
    );
  const change = (patch: Partial<typeof fields>) => {
    setError("");
    update(patch);
  };
  async function submit(kind: "save" | "delete" | "preview" | "link") {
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
        if (kind === "link") {
          workspace.setOverlay({
            type: "settings",
            tab: "automation",
            automationSeed: { ruleId: saved.id },
          });
          return;
        }
      }
      close();
    } catch (e) {
      setError(parseBackendError(e).message);
    } finally {
      setBusy(false);
    }
  }
  if (adding !== undefined)
    return (
      <CreateFolderModal
        onlineOnly
        accountId={fields.accountScope}
        onCancel={() => setAdding(undefined)}
        onCreated={(folder) => {
          change({
            actions: fields.actions.map((item, i) =>
              i === adding ? { ...item, target: folder.id } : item,
            ),
          });
          setAdding(undefined);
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
        fields.actions.some((a) => a.type === "move")
          ? t("folders.ruleHint")
          : undefined
      }
      maxWidth={760}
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
          onLink={draft.enabled ? () => void submit("link") : undefined}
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
      <ConditionTree
        title={t("workflow.filters")}
        scope="inbox"
        nodes={fields.conditions}
        mode={fields.matchMode}
        exclude={fields.exclude}
        onExclude={(exclude) => change({ exclude })}
        onChange={(conditions, matchMode) => change({ conditions, matchMode })}
      />
      <RuleActions
        actions={fields.actions}
        accountId={fields.accountScope}
        onChange={(actions) => change({ actions })}
        create={setAdding}
      />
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
