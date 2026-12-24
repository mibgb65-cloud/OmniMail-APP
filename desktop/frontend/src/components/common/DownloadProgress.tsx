import { useI18n } from "../../i18n";
import { useDownloads, type DownloadScope } from "../../state/transferProgress";
import { formatBytes } from "../../state/storageHelpers";
import { Icon } from "./Icon";

interface Props {
  accountId?: string | null;
  folder?: string;
  scope: DownloadScope;
}

function size(bytes: number) {
  return bytes < 1024 ? `${bytes} B` : formatBytes(bytes);
}

export function DownloadProgress({ accountId, folder, scope }: Props) {
  const { t } = useI18n();
  const transfers = useDownloads().filter(
    (d) =>
      d.scope === scope &&
      (!accountId || accountId === d.accountId) &&
      (!folder || folder === d.folder),
  );
  if (!transfers.length) return null;
  let speed = 0,
    bytes = 0,
    done = 0,
    total = 0;
  for (const d of transfers) {
    speed += d.bytesPerSecond;
    bytes += d.downloadedBytes;
    done += d.batchDone;
    total += d.batchTotal;
  }
  const batch = t(
    transfers.length > 1 ? "fullSync.liveBatches" : "fullSync.liveBatch",
    { done, total, count: transfers.length },
  );
  return (
    <div className="download-progress" aria-live="off">
      <div className="download-stats">
        <strong>
          <Icon name="download" size={12} />
          {size(speed)}/s
        </strong>
        <span>{t("fullSync.downloaded", { size: size(bytes) })}</span>
        <span>{batch}</span>
      </div>
      <progress aria-label={batch} value={done} max={total} />
    </div>
  );
}
