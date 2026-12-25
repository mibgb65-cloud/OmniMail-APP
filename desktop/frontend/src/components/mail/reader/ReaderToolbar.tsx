import { Button } from "../../ui/button";
import { useCallback, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import type { MailItem } from "../../../types/mail";
import type { DarkHtmlMode } from "../../../types/settings";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { LabelPickerPopover } from "../LabelPickerPopover";
import { HtmlThemeModeToggle } from "./HtmlThemeModeToggle";
import { ReaderMoreMenu } from "./ReaderMoreMenu";
import { getReaderToolbarSlotStyles } from "./readerToolbarLayout";
import {
  READER_LABEL_SHORTCUT_EVENT,
  useReaderLabelShortcut,
  useReaderToolbarActions,
} from "./useReaderToolbarActions";
import { useReaderToolbarLayout } from "./useReaderToolbarLayout";

export { READER_LABEL_SHORTCUT_EVENT };

export function ReaderToolbar({
  mail,
  currentIndex,
  totalCount,
  scrolled = false,
  showHtmlThemeToggle = false,
  htmlThemeMode = "adaptive",
  onHtmlThemeModeChange,
  onNavigate,
}: {
  mail: MailItem;
  currentIndex: number;
  totalCount: number;
  scrolled?: boolean;
  showHtmlThemeToggle?: boolean;
  htmlThemeMode?: DarkHtmlMode;
  onHtmlThemeModeChange?: (mode: DarkHtmlMode) => void;
  onNavigate: (delta: -1 | 1) => void;
}) {
  const { lang, t } = useI18n();
  // 为正文主题切换器和相邻按钮间距一起预留空间。
  const reservedToggleWidth =
    showHtmlThemeToggle && onHtmlThemeModeChange
      ? lang === "en-US"
        ? 217
        : 166
      : 0;
  const { ref, layout } = useReaderToolbarLayout(reservedToggleWidth);
  const labelBtnRef = useRef<HTMLButtonElement | null>(null);
  const moreBtnRef = useRef<HTMLButtonElement | null>(null);
  const [labelAnchor, setLabelAnchor] = useState<HTMLElement | null>(null);

  const toggleAnchor = useCallback((target: HTMLElement | null) => {
    setLabelAnchor((prev) => (prev ? null : target));
  }, []);

  const { actions, handleDelete } = useReaderToolbarActions(mail, (el) =>
    toggleAnchor(el ?? labelBtnRef.current ?? moreBtnRef.current ?? null),
  );
  useReaderLabelShortcut(labelBtnRef, moreBtnRef, ref, toggleAnchor);

  const deleteTip = t(
    mail.folder === "trash"
      ? "reader.permanentDeleteTip"
      : "reader.moveToTrashTip",
  );
  const visibleActions = actions.filter((a) => layout.actions.includes(a.id));
  const foldedActions = actions.filter((a) => !layout.actions.includes(a.id));
  const navText = `${currentIndex + 1} / ${totalCount}`;

  return (
    <div
      ref={ref}
      className="reader-toolbar"
      style={getReaderToolbarSlotStyles(lang)}
      data-scrolled={scrolled}
      data-tool-density={layout.density}
    >
      <div className="reader-toolbar-group">
        {visibleActions.map((act) => {
          const isLabel = act.id === "label";
          const isOpen = isLabel && labelAnchor !== null;
          return (
            <Button
              variant="ghost"
              size="sm"
              key={act.id}
              data-action={act.id}
              ref={isLabel ? labelBtnRef : undefined}
              aria-expanded={isLabel ? isOpen : undefined}
              className={`reader-act-btn${isOpen ? " is-label-open" : ""}`}
              aria-label={act.label}
              title={layout.density === "icons" ? act.label : undefined}
              onMouseDown={isLabel ? (e) => e.stopPropagation() : undefined}
              onClick={(e) => act.onSelect(e.currentTarget)}
            >
              {act.icon && <Icon name={act.icon} size={15} />}
              <span>{act.label}</span>
            </Button>
          );
        })}
        {showHtmlThemeToggle && onHtmlThemeModeChange && (
          <HtmlThemeModeToggle
            mode={htmlThemeMode}
            iconOnly={layout.density === "icons"}
            onChange={onHtmlThemeModeChange}
          />
        )}
        {layout.showDelete && (
          <Tooltip label={deleteTip} shortcut="Del">
            <Button
              variant="icon"
              className="reader-icon-btn"
              data-action="delete"
              onClick={handleDelete}
              aria-label={t("reader.deleteMailAria")}
            >
              <Icon name="trash" size={15} />
            </Button>
          </Tooltip>
        )}
        <ReaderMoreMenu
          mail={mail}
          onDelete={handleDelete}
          foldedItems={foldedActions}
          triggerRef={moreBtnRef}
        />
      </div>

      <div className="reader-toolbar-group reader-toolbar-nav">
        {layout.showCount && totalCount > 0 && (
          <span className="reader-nav-count" title={navText}>
            {navText}
          </span>
        )}
        <Tooltip label={t("reader.prevMailTip")} shortcut="K">
          <Button
            variant="icon"
            className="reader-icon-btn"
            disabled={currentIndex <= 0}
            onClick={() => onNavigate(-1)}
            aria-label={t("reader.prevMailTip")}
          >
            <Icon name="chevronLeft" size={15} />
          </Button>
        </Tooltip>
        <Tooltip label={t("reader.nextMailTip")} shortcut="J">
          <Button
            variant="icon"
            className="reader-icon-btn"
            disabled={currentIndex >= totalCount - 1}
            onClick={() => onNavigate(1)}
            aria-label={t("reader.nextMailTip")}
          >
            <Icon name="chevronRight" size={15} />
          </Button>
        </Tooltip>
      </div>

      {labelAnchor && (
        <LabelPickerPopover
          mailIds={[mail.id]}
          anchorEl={labelAnchor}
          onClose={() => setLabelAnchor(null)}
        />
      )}
    </div>
  );
}
