import { useI18n } from "../../i18n";
import type { StorageBreakdown } from "../../services/backendClient";
import { formatBytes } from "../../state/storageHelpers";
import { useApp } from "../../state/AppContext";
import "./storageUsage.css";

const colors = ["#3270ce", "#8b7ad9", "#389587", "#bd823d"];

export function StorageUsage({
  breakdown,
}: {
  breakdown: StorageBreakdown | null;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const items = breakdown
    ? [
        {
          name: t("mailWorkflow.originals"),
          bytes: breakdown.rawMessagesBytes,
        },
        { name: t("mailWorkflow.index"), bytes: breakdown.databaseBytes },
        { name: t("mailWorkflow.cached"), bytes: breakdown.attachmentsBytes },
        { name: t("mailWorkflow.other"), bytes: breakdown.logsAndExportsBytes },
      ]
    : workspace.accounts.map((account) => ({
        name: account.name || account.email,
        bytes: account.storageMb * 1024 * 1024,
      }));
  if (!items.some((item) => item.bytes > 0)) return null;
  return (
    <div className="storage-usage">
      <div className="storage-bar" aria-hidden="true">
        {items.map(
          (item, index) =>
            item.bytes > 0 && (
              <span
                key={index}
                style={{
                  flex: item.bytes,
                  backgroundColor: colors[index % colors.length],
                }}
              />
            ),
        )}
      </div>
      <ul>
        {items.map((item, index) => (
          <li key={index}>
            <span style={{ backgroundColor: colors[index % colors.length] }} />
            <span className="truncate" title={item.name}>
              {item.name}
            </span>
            <strong>{formatBytes(item.bytes)}</strong>
          </li>
        ))}
      </ul>
    </div>
  );
}
