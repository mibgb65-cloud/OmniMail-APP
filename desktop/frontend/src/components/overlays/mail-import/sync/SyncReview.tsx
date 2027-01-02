import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../../i18n";
import { importCount } from "../../../../state/mailImportResult";
import {
  SyncTargetPicker,
  initialSelection,
  syncTarget,
  useNameError,
} from "./SyncTargetPicker";
import type {
  ImportSyncPlan,
  ImportSyncTarget,
} from "../../../../../bindings/omnimail/internal/syncer/models";
import { Button } from "../../../ui/button";
import { Icon } from "../../../common/Icon";
export type SyncPlan = ImportSyncPlan;
export type SyncChoice = boolean | ImportSyncTarget;

interface Props {
  plan: SyncPlan;
  busy: boolean;
  onCancel: () => void;
  onSync: (choice: SyncChoice) => void;
}

export function SyncConfirmation(props: Props) {
  const { t } = useI18n();
  const dialog = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const node = dialog.current;
    node?.showModal();
    return () => node?.close();
  }, []);
  return (
    <dialog
      ref={dialog}
      className="import-sync-dialog"
      aria-label={t("mailImport.syncToMailbox")}
      onKeyDown={(e) => e.stopPropagation()}
      onCancel={(e) => {
        e.preventDefault();
        if (!props.busy) props.onCancel();
      }}
    >
      <div className="import-sync import-sync-review">
        <SyncReview key={props.plan.id} {...props} />
      </div>
    </dialog>
  );
}

export function SyncReview({ plan, busy, onCancel, onSync }: Props) {
  const { t } = useI18n();
  const title = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    title.current?.focus({ preventScroll: true });
  }, [plan.id]);
  const [selection, setSelection] = useState(() => initialSelection(plan));
  const original = selection.mode === "original";
  const create = selection.mode === "new";
  const missing = original ? (plan.missing ?? []) : [];
  const blocked = original ? (plan.unavailable ?? []) : [];
  const canSync = plan.folders > blocked.length;
  const error = useNameError(plan, selection);
  const ready =
    original ||
    (create ? !!selection.name.trim() && !error : !!selection.existing);
  return (
    <>
      <header>
        <h3 tabIndex={-1} ref={title}>
          {t("mailImport.syncEmail", { email: plan.email })}
        </h3>
        <p>
          {t("mailImport.syncScope", {
            count: importCount(plan.total),
            folders: importCount(plan.folders),
          })}
        </p>
      </header>
      <SyncTargetPicker
        plan={plan}
        value={selection}
        onChange={setSelection}
        busy={busy}
        error={error}
      />
      {!!missing.length && (
        <>
          <strong>{t("mailImport.syncMissing")}</strong>
          <ul>
            {missing.map((name) => (
              <li key={name}>
                <Icon name="folder" size={15} />
                <span>{name}</span>
              </li>
            ))}
          </ul>
        </>
      )}
      {!!blocked.length && (
        <p className="client-warning">
          {t("mailImport.syncFallback")} {blocked.join("、")}
        </p>
      )}
      {plan.textOnly > 0 && (
        <p>{t("mailImport.textOnly", { count: importCount(plan.textOnly) })}</p>
      )}
      {plan.incomplete > 0 && (
        <p>
          {t("mailImport.attachmentMissing", {
            count: importCount(plan.incomplete),
          })}
        </p>
      )}
      <div className="import-sync-actions">
        <Button size="sm" variant="ghost" disabled={busy} onClick={onCancel}>
          {t("mailImport.syncLater")}
        </Button>
        {missing.length > 0 && plan.matched > 0 && (
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            onClick={() => onSync(false)}
          >
            {t("mailImport.syncExisting")}
          </Button>
        )}
        {canSync && (
          <Button
            size="sm"
            disabled={busy || !ready}
            onClick={() =>
              onSync(original ? !!missing.length : syncTarget(selection))
            }
          >
            {t(
              missing.length || create
                ? "mailImport.syncApprove"
                : !original && plan.total === 0
                  ? "mailImport.syncCombine"
                  : "mailImport.syncToMailbox",
            )}
          </Button>
        )}
      </div>
    </>
  );
}
