import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { normalizeComposeHref } from "./composeRichHtml";

interface ComposeLinkPopoverProps {
  initialText: string;
  initialUrl?: string;
  editingExisting?: boolean;
  onConfirm: (url: string, displayText: string) => void;
  onRemove?: () => void;
  onClose: () => void;
}

export function ComposeLinkPopover({
  initialText,
  initialUrl = "",
  editingExisting = false,
  onConfirm,
  onRemove,
  onClose,
}: ComposeLinkPopoverProps) {
  const { t } = useI18n();
  const [text, setText] = useState(initialText);
  const [url, setUrl] = useState(initialUrl);
  const [error, setError] = useState("");
  const popoverRef = useRef<HTMLDivElement>(null);
  const urlInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    urlInputRef.current?.focus();
    urlInputRef.current?.select();
  }, []);

  useEffect(() => {
    const onPointerDown = (e: MouseEvent) => {
      if (
        popoverRef.current &&
        !popoverRef.current.contains(e.target as Node)
      ) {
        onClose();
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        onClose();
      }
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [onClose]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const normalized = normalizeComposeHref(url);
    if (!normalized) {
      setError(t("compose.linkInvalidUrl"));
      return;
    }
    onConfirm(normalized, text.trim() || normalized);
  };

  return (
    <div
      ref={popoverRef}
      className="compose-link-popover"
      role="dialog"
      aria-label={t(
        editingExisting
          ? "compose.linkPopoverEditTitle"
          : "compose.linkPopoverTitle",
      )}
      onMouseDown={(e) => e.stopPropagation()}
    >
      <div className="compose-link-popover-head">
        <span>
          {t(
            editingExisting
              ? "compose.linkPopoverEditTitle"
              : "compose.linkPopoverTitle",
          )}
        </span>
        <Button
          variant="icon"
          style={{ width: 22, height: 22 }}
          aria-label={t("common.close")}
          onClick={onClose}
        >
          <Icon name="x" size={12} />
        </Button>
      </div>
      <form className="compose-link-popover-body" onSubmit={handleSubmit}>
        <Label className="compose-link-field">
          <span>{t("compose.linkTextLabel")}</span>
          <Input
            type="text"

            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={t("compose.linkTextPlaceholder")}
          />
        </Label>
        <Label className="compose-link-field">
          <span>{t("compose.linkUrlLabel")}</span>
          <Input
            ref={urlInputRef}
            type="text"

            value={url}
            onChange={(e) => {
              setUrl(e.target.value);
              if (error) setError("");
            }}
            placeholder={t("compose.linkUrlPlaceholder")}
          />
        </Label>
        {error && <div className="compose-link-error">{error}</div>}
        <div className="compose-link-actions">
          {editingExisting && onRemove && (
            <Button
              variant="ghost"
              size="sm"
              className="compose-link-remove-btn"
              onClick={onRemove}
            >
              {t("compose.linkRemoveBtn")}
            </Button>
          )}
          <div className="compose-link-actions-right">
            <Button variant="ghost" size="sm" onClick={onClose}>
              {t("common.cancel")}
            </Button>
            <Button size="sm" type="submit">
              {t(
                editingExisting
                  ? "compose.linkUpdateBtn"
                  : "compose.linkConfirmBtn",
              )}
            </Button>
          </div>
        </div>
      </form>
    </div>
  );
}
