import { useState } from "react";
import { useI18n, type TranslationKey } from "../../../../i18n";
import { CustomSelect } from "../../../common/CustomSelect";
import { Checkbox } from "../../../common/Checkbox";
import { Icon } from "../../../common/Icon";
import { Button } from "../../../ui/button";
import { ClientSourceRow, useTargetOptions } from "./ClientSourceRow";
import type { ImportPlan } from "./useClientImport";
import "./clients.css";

const notices: Record<string, TranslationKey> = {
  foxmail: "mailImport.foxmailSkipped",
  mailmaster: "mailImport.masterSkipped",
  partial: "mailImport.partialApple",
  unreadable: "mailImport.unreadable",
  incomplete: "mailImport.incomplete",
  desktop: "mailImport.desktopOnly",
};

export function ClientSources({ plan }: { plan: ImportPlan }) {
  const { t } = useI18n();
  const options = useTargetOptions();
  const { rows, selected, scanning, busy, error } = plan;
  const count = selected.length;
  const empty = rows.length === 0;
  const desktopOnly = plan.notices.includes("desktop");
  const picked = rows.map((row) => row.source.id);
  const targets = options.slice(0, -1);
  const [visible, setVisible] = useState(40);
  return (
    <div className="client-import" aria-busy={scanning}>
      {empty ? (
        <div className="client-empty" role="status">
          <span className="client-empty-mark">
            <Icon
              name={scanning ? "search" : error ? "alertCircle" : "folderOpen"}
              size={25}
            />
          </span>
          <strong>
            {t(
              scanning
                ? "mailImport.statusScanning"
                : error
                  ? "mailImport.scanFailed"
                  : "mailImport.noSources",
            )}
          </strong>
          {!scanning && <p>{error || t("mailImport.addHint")}</p>}
        </div>
      ) : (
        <>
          <div className="client-toolbar">
            <Checkbox
              checked={count === rows.length}
              indeterminate={count > 0 && count < rows.length}
              disabled={busy}
              ariaLabel={t("mailImport.selectAll")}
              onChange={(checked) => plan.update(picked, { checked })}
            >
              {t("mailImport.selected", { count, total: rows.length })}
            </Checkbox>
            <Button
              variant="ghost"
              size="sm"
              disabled={busy}
              onClick={() => void plan.scan("auto")}
            >
              <Icon name="refresh" size={14} />
              {t(scanning ? "mailImport.scanningBtn" : "mailImport.rescan")}
            </Button>
          </div>
          {error && (
            <p role="alert" className="client-warning">
              {error}
            </p>
          )}
          {plan.missing > 0 && (
            <p className="client-warning" role="status">
              {t(
                plan.missing === 1
                  ? "mailImport.missingOne"
                  : "mailImport.missingTarget",
                { count: plan.missing },
              )}
            </p>
          )}
        </>
      )}
      {!desktopOnly && (
        <div className="client-add">
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            onClick={() => void plan.scan("folder")}
          >
            <Icon name="folder" size={15} />
            {t("mailImport.addFolder")}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            onClick={() => void plan.scan("files")}
          >
            <Icon name="file" size={15} />
            {t("mailImport.addFiles")}
          </Button>
          {count > 1 && targets.length > 0 && (
            <div className="client-bulk">
              <CustomSelect
                compact
                fullWidth
                value=""
                ariaLabel={t("mailImport.bulkTarget")}
                options={[
                  { value: "", label: t("mailImport.bulkTarget") },
                  ...targets,
                ]}
                disabled={busy || Boolean(plan.archiveFor)}
                onChange={(accountId) => {
                  if (accountId)
                    plan.update(
                      selected.map((row) => row.source.id),
                      { accountId },
                    );
                }}
              />
            </div>
          )}
          {empty && (
            <Button
              variant="ghost"
              size="sm"
              disabled={busy}
              onClick={() => void plan.scan("auto")}
            >
              <Icon name="refresh" size={14} />
              {t("mailImport.rescan")}
            </Button>
          )}
        </div>
      )}
      {!empty && (
        <>
          <div className="client-list">
            {rows.slice(0, visible).map((row) => (
              <ClientSourceRow
                key={row.source.id}
                row={row}
                plan={plan}
                options={options}
              />
            ))}
          </div>
          {rows.length > visible && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setVisible((n) => n + 40)}
            >
              {t("mailImport.showMore", { count: rows.length - visible })}
            </Button>
          )}
        </>
      )}
      {plan.notices
        .filter((code) => notices[code])
        .map((code) => (
          <p className="client-note" key={code}>
            <Icon name="info" size={14} />
            {t(notices[code])}
          </p>
        ))}
      {!empty && (
        <p className="client-note">
          <Icon name="shield" size={15} />
          {t(
            plan.canRecover
              ? "mailImport.foxmailPolicy"
              : "mailImport.localPolicy",
          )}
        </p>
      )}
    </div>
  );
}
