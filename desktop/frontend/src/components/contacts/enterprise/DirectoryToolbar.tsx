import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { Label } from "../../ui/label";
import { Input } from "../../ui/input";

interface Props {
  local?: boolean;
  query: string;
  setQuery: (value: string) => void;
  busy: boolean;
  syncing?: boolean;
  error: string;
  updatedAt?: number;
  refresh: () => void;
  onEnter: () => void;
}

export function DirectoryToolbar({
  local,
  query,
  setQuery,
  busy,
  syncing,
  error,
  updatedAt,
  refresh,
  onEnter,
}: Props) {
  const { t, lang } = useI18n();
  const search = t(local ? "enterprise.localSearch" : "enterprise.search");
  const date = updatedAt
    ? new Date(updatedAt).toLocaleString(lang, {
        month: "numeric",
        day: "numeric",
        hour: "2-digit",
        minute: "2-digit",
      })
    : "";
  return (
    <>
      <div className="ed-toolbar">
        <Label className="ed-search">
          <Icon name="search" size={17} />
          <Input
            variant="plain"
            autoFocus
            type="search"
            maxLength={160}
            aria-label={search}
            placeholder={search}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (
                e.key !== "Enter" ||
                e.nativeEvent.isComposing ||
                !query.trim()
              )
                return;
              e.preventDefault();
              onEnter();
            }}
          />
        </Label>
        {!local && (
          <>
            <span role="status" className="ed-status">
              {busy
                ? t(syncing ? "enterprise.syncing" : "enterprise.reading")
                : date
                  ? t("enterprise.stats", { date })
                  : null}
            </span>
            <Button
              variant="icon"
              title={t("enterprise.refresh")}
              aria-label={t("enterprise.refresh")}
              disabled={busy}
              onClick={refresh}
            >
              <Icon name="refresh" size={16} />
            </Button>
          </>
        )}
      </div>
      {!local && error && (
        <div role="alert" className="ed-error">
          <Icon name="alertCircle" size={16} />
          {error} {date && t("enterprise.cached")}
        </div>
      )}
    </>
  );
}
