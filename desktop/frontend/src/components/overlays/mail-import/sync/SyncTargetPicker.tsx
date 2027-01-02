import { Button } from "../../../ui/button";
import { Label } from "../../../ui/label";
import type {
  ImportSyncPlan,
  ImportSyncTarget,
} from "../../../../../bindings/omnimail/internal/syncer/models";
import { useI18n } from "../../../../i18n";
import { FolderChoices, chooseWithKeys } from "./FolderChoices";
import { Input } from "../../../ui/input";
import "./targets.css";

export type Selection = {
  mode: "original" | "existing" | "new";
  existing: string;
  parent: string;
  name: string;
};

export function initialSelection(plan: ImportSyncPlan): Selection {
  return {
    mode: plan.suggestedId ? "existing" : "original",
    existing: plan.suggestedId || "",
    parent: "",
    name: plan.suggestedName || "",
  };
}

export function syncTarget(s: Selection): ImportSyncTarget {
  const create = s.mode === "new";
  return {
    create,
    folderId: create ? s.parent : s.existing,
    name: create ? s.name.trim() : "",
  };
}

export function useNameError(plan: ImportSyncPlan, s: Selection) {
  const { t } = useI18n();
  const name = s.name.trim();
  if (s.mode !== "new" || !name) return "";
  const parent = plan.targets?.find((f) => f.id === s.parent);
  const delimiter = parent?.delimiter ?? plan.delimiter;
  if (/[*/%\\]/u.test(name)) return t("folders.badName");
  if (
    name === "." ||
    name === ".." ||
    Array.from(name).length > 100 ||
    Array.from(name).some((c) => c.charCodeAt(0) < 32)
  )
    return t("mailImport.syncBadName");
  if (delimiter && name.includes(delimiter))
    return t("mailImport.syncDelimiter", { delimiter });
  const path = parent ? parent.path + delimiter + name : name;
  if (plan.targets?.some((f) => f.path.toLowerCase() === path.toLowerCase()))
    return t("folders.duplicate");
  return "";
}

export function SyncTargetPicker({
  plan,
  value,
  onChange,
  error,
  busy,
}: {
  plan: ImportSyncPlan;
  value: Selection;
  onChange: (next: Selection) => void;
  error: string;
  busy: boolean;
}) {
  const { t } = useI18n();

  const modes = {
    original: t("mailImport.syncOriginal"),
    existing: t("mailImport.syncChoose"),
    new: t("folders.new"),
  };
  if (!plan.targets) return null;
  const create = value.mode === "new";
  return (
    <fieldset className="sync-target" disabled={busy}>
      <div
        className="sync-modes"
        onKeyDown={chooseWithKeys}
        role="radiogroup"
        aria-label={t("mailImport.syncMode")}
      >
        {(["original", "existing", "new"] as const).map((mode) => (
          <Button
            key={mode}
            variant="plain"
            role="radio"
            aria-checked={mode === value.mode}
            tabIndex={mode === value.mode ? 0 : -1}
            onClick={() => onChange({ ...value, mode })}
          >
            {modes[mode]}
          </Button>
        ))}
      </div>
      {value.mode !== "original" && (
        <>
          {create && (
            <Label className="sync-field">
              {t("folders.name")}
              <Input
                placeholder={t("folders.nameHint")}
                value={value.name}
                aria-invalid={!!error}
                onChange={(e) => onChange({ ...value, name: e.target.value })}
              />
              {error && (
                <p role="alert" className="client-warning">
                  {error}
                </p>
              )}
            </Label>
          )}
          <FolderChoices
            key={value.mode}
            folders={plan.targets}
            create={create}
            selected={create ? value.parent : value.existing}
            onChange={(id) =>
              onChange({ ...value, [create ? "parent" : "existing"]: id })
            }
          />
          {plan.folders > 1 && plan.total > 0 && (
            <p>{t("mailImport.syncMerge")}</p>
          )}
          {plan.total === 0 && <p>{t("mailImport.syncEmpty")}</p>}
        </>
      )}
    </fieldset>
  );
}
