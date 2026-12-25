import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { extractClipboardImages } from "../compose/editor/composeClipboard";

export function SignatureImageUrlPopover({
  onConfirm,
  onFile,
  onClose,
}: {
  onConfirm: (url: string) => void;
  onFile: (file: File) => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const input = useRef<HTMLInputElement>(null);
  const [imgUrl, setImgUrl] = useState("");
  const [imgErr, setImgErr] = useState("");

  const confirmImage = () => {
    const trimmed = imgUrl.trim();
    if (!/^https?:\/\/\S+$/i.test(trimmed)) {
      setImgErr(t("settings.signatureImageInvalidUrl"));
      return;
    }
    onConfirm(trimmed);
    setImgUrl("");
    setImgErr("");
    onClose();
  };

  return (
    <div className="compose-link-popover sig-img-popover">
      <Input
        variant="plain"
        ref={input}
        hidden
        type="file"
        aria-label={t("settings.signaturePickImage")}
        accept="image/png,image/jpeg,image/gif,image/webp,image/bmp"
        onChange={(event) => {
          const file = event.currentTarget.files?.[0];
          if (!file) return;
          onFile(file);
          onClose();
        }}
      />
      <Label className="text-xs text-muted">
        {t("settings.signatureImageUrlPrompt")}
        <Input
          type="url"
          style={{ marginTop: 4 }}
          value={imgUrl}
          placeholder={t("settings.signatureImageUrlPlaceholder")}
          onPaste={(event) => {
            const [file] = extractClipboardImages(event.clipboardData);
            if (!file) return;
            event.preventDefault();
            onFile(file);
            onClose();
          }}
          onChange={(e) => {
            setImgUrl(e.target.value);
            if (imgErr) setImgErr("");
          }}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              confirmImage();
            } else if (e.key === "Escape") {
              onClose();
            }
          }}
        />
      </Label>
      {imgErr && <div className="text-xs text-danger">{imgErr}</div>}
      <div className="row" style={{ justifyContent: "flex-end", gap: 6 }}>
        <Button
          variant="secondary"
          size="sm"
          style={{ marginRight: "auto" }}
          onClick={() => input.current?.click()}
        >
          {t("settings.signaturePickImage")}
        </Button>
        <Button variant="ghost" size="sm" onClick={onClose}>
          {t("common.cancel")}
        </Button>
        <Button size="sm" onClick={confirmImage}>
          {t("settings.signatureImageConfirmBtn")}
        </Button>
      </div>
    </div>
  );
}
