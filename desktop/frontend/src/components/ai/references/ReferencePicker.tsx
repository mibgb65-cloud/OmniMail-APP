import type { useComposer } from "../codex/useComposer";
import { OmniSharing } from "../omni/OmniSharing";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import {
  isUploadImage,
  kindLabel,
  referenceIcon,
  referenceKey,
} from "./targets";
import { AgentUploadImageThumbs } from "../AgentUploadImageThumbs";
import type { useReferencePicker } from "./useReferencePicker";

export function ReferencePicker({
  picker: p,
  composer,
}: {
  composer: ReturnType<typeof useComposer>;
  picker: ReturnType<typeof useReferencePicker>;
}) {
  const { t } = useI18n();
  if (!p.references) return null;
  const { items, source, pending, failed } = p.options;
  const selected = p.references.selected;
  const uploadImages = selected.filter(isUploadImage);
  const chips = selected.filter((item) => !isUploadImage(item));
  const noSource = source.kind === "none";
  const mode =
    p.omni && source.kind === "mail" ? t("omni.currentMail") : t("collab.auto");
  return (
    <div className="agent-references" id={p.listId + "-host"}>
      <div className="agent-reference-strip" aria-label={t("collab.source")}>
        <Button
          variant="plain"
          className="agent-reference-choose"
          aria-label={t("collab.pick")}
          aria-describedby={!selected.length ? p.listId + "-source" : undefined}
          aria-haspopup="listbox"
          aria-expanded={p.open}
          aria-controls={p.open ? p.listId : undefined}
          title={
            selected.length || noSource
              ? t("collab.pick")
              : t("collab.follow") + " · " + source.label
          }
          onClick={p.toggle}
        >
          <Icon name="atSymbol" size={18} />
          {!selected.length && (
            <span className="agent-reference-auto" id={p.listId + "-source"}>
              {!noSource && (
                <span className="agent-reference-mode">{mode}</span>
              )}
              {!noSource && (!p.omni || source.kind !== "mail") && (
                <Icon name={referenceIcon(source)} size={14} />
              )}
              <span className="truncate">{source.label}</span>
              <Icon name="chevronDown" size={12} />
            </span>
          )}
        </Button>
        {selected.length > 0 && (
          <div className="agent-reference-chips">
            {chips.map((item) => (
              <Button
                variant="plain"
                key={referenceKey(item)}
                className="agent-reference-chip"
                title={item.label}
                aria-label={t("collab.remove", { name: item.label })}
                onClick={() => p.references.remove(item)}
              >
                <Icon name={referenceIcon(item)} size={14} />
                <span className="truncate">{item.label}</span>
                <Icon name="x" size={12} />
              </Button>
            ))}
          </div>
        )}
        {composer.includeChat && (
          <Button
            variant="plain"
            className="agent-reference-chip agent-reference-history"
            aria-label={t("omni.removeHistory")}
            title={t("omni.removeHistory")}
            onClick={() => composer.setIncludeChat(false)}
          >
            {t("omni.included")}
            <Icon name="x" size={12} />
          </Button>
        )}
      </div>
      <AgentUploadImageThumbs
        items={uploadImages}
        onRemove={p.references.remove}
      />
      {p.open && (
        <div className="agent-reference-menu" onKeyDown={p.onMenuKeyDown}>
          {p.showSharing && (
            <OmniSharing composer={composer} onDone={p.finish} />
          )}
          <div
            className="agent-reference-list"
            id={p.listId}
            role="listbox"
            aria-label={t("collab.pick")}
          >
            {items.map((item, i) => (
              <Button
                variant="plain"
                key={referenceKey(item)}
                id={p.listId + "-" + i}
                role="option"
                aria-selected={i === p.index}
                tabIndex={-1}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => p.pick(item)}
              >
                <Icon name={referenceIcon(item)} size={16} />
                <span className="agent-option-text">
                  <span className="truncate">{item.label}</span>
                  {item.detail && (
                    <small className="truncate">{item.detail}</small>
                  )}
                </span>
                <small>{kindLabel(item)}</small>
              </Button>
            ))}
            {(pending || failed || !items.length) && (
              <span role="status">
                {t(
                  pending
                    ? "collab.searching"
                    : failed
                      ? "collab.unavailable"
                      : "collab.noMatch",
                )}
              </span>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
