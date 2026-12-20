import { useI18n } from "../../../i18n";
import { Input } from "../../ui/input";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { IconAction } from "./IconAction";
import type { useFind } from "./search";

interface Props {
  inputRef: React.RefObject<HTMLInputElement | null>;
  find: ReturnType<typeof useFind>;
  zoom: number;
  setZoom: (zoom: number) => void;
  page: number;
  count: number;
  go: (page: number) => void;
  rotate?: () => void;
  freeze?: boolean;
  toggleFreeze: () => void;
  copy: () => void;
}
export function PreviewToolbar({
  inputRef,
  find,
  zoom,
  setZoom,
  page,
  count,
  go,
  rotate,
  freeze,
  toggleFreeze,
  copy,
}: Props) {
  const { t } = useI18n();
  return (
    <div className="doc-toolbar">
      <div className="doc-find">
        <Icon name="search" size={15} />
        <Input
          variant="plain"
          ref={inputRef}
          value={find.value}
          maxLength={120}
          aria-label={t("documentPreview.find")}
          placeholder={t("documentPreview.find")}
          onChange={(e) => find.change(e.target.value)}
          onKeyDown={(e) => {
            if (e.nativeEvent.isComposing) return;
            if (e.key === "Enter") {
              e.preventDefault();
              find.step(e.shiftKey ? -1 : 1);
            }
            if (e.key === "Escape" && find.value) {
              e.preventDefault();
              e.stopPropagation();
              find.change("");
            }
          }}
        />
        {find.value && (
          <>
            <span role="status" className="doc-counter">
              {find.busy
                ? "…"
                : find.count
                  ? `${find.position}/${find.count}${find.count === 2000 ? "+" : ""}`
                  : t("documentPreview.noMatches")}
            </span>
            <IconAction
              icon="chevronUp"
              label={t("documentPreview.prevHit")}
              onClick={() => find.step(-1)}
              disabled={!find.count}
            />
            <IconAction
              icon="chevronDown"
              label={t("documentPreview.nextHit")}
              onClick={() => find.step(1)}
              disabled={!find.count}
            />
            <IconAction
              icon="x"
              label={t("documentPreview.clear")}
              onClick={() => {
                find.change("");
                inputRef.current?.focus();
              }}
            />
          </>
        )}
      </div>
      {count > 1 && freeze === undefined && (
        <div className="doc-controls doc-pages">
          <IconAction
            icon="chevronLeft"
            label={t("documentPreview.previous")}
            onClick={() => go(page - 1)}
            disabled={!page}
          />
          <Input
            key={page}
            variant="plain"
            className="doc-page-number"
            inputMode="numeric"
            aria-label={t("documentPreview.jump")}
            defaultValue={page + 1}
            onFocus={(e) => e.currentTarget.select()}
            onKeyDown={(e) => {
              if (e.key === "Enter") e.currentTarget.blur();
            }}
            onBlur={(e) => {
              const value = Number(e.currentTarget.value);
              e.currentTarget.value = String(page + 1);
              if (Number.isInteger(value) && value >= 1 && value <= count)
                go(value - 1);
            }}
          />
          <span>/ {count}</span>
          <IconAction
            icon="chevronRight"
            label={t("documentPreview.next")}
            onClick={() => go(page + 1)}
            disabled={page === count - 1}
          />
        </div>
      )}
      {freeze !== undefined && (
        <Button
          variant="plain"
          className="doc-freeze"
          aria-pressed={freeze}
          onClick={toggleFreeze}
        >
          <Icon name="tableCells" size={15} />
          {t("documentPreview.freeze")}
        </Button>
      )}
      <div className="doc-controls">
        <IconAction
          icon="minus"
          label={t("imageLightbox.zoomOutTip")}
          onClick={() => setZoom(zoom - 10)}
          disabled={zoom <= 60}
        />
        <Button
          variant="plain"
          className="doc-scale"
          title={t("documentPreview.resetZoom")}
          onClick={() => setZoom(100)}
        >
          {zoom}%
        </Button>
        <IconAction
          icon="plus"
          label={t("imageLightbox.zoomInTip")}
          onClick={() => setZoom(zoom + 10)}
          disabled={zoom >= 240}
        />
        {rotate && (
          <IconAction
            icon="refresh"
            label={t("imageLightbox.rotateRightTip")}
            onClick={rotate}
          />
        )}
        <IconAction
          icon="copy"
          label={t("documentPreview.copy")}
          onClick={copy}
        />
      </div>
    </div>
  );
}
