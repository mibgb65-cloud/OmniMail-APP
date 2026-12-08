import { useState } from "react";
import { useI18n } from "../../i18n";

export function SignatureImageUrlPopover({
  onConfirm,
  onClose,
}: {
  onConfirm: (url: string) => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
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
      <label className="text-xs text-muted">
        {t("settings.signatureImageUrlPrompt")}
        <input
          type="url"
          className="input"
          style={{ marginTop: 4 }}
          value={imgUrl}
          placeholder={t("settings.signatureImageUrlPlaceholder")}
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
      </label>
      {imgErr && <div className="text-xs text-danger">{imgErr}</div>}
      <div className="row" style={{ justifyContent: "flex-end", gap: 6 }}>
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={onClose}
        >
          {t("common.cancel")}
        </button>
        <button
          type="button"
          className="btn btn-primary btn-sm"
          onClick={confirmImage}
        >
          {t("settings.signatureImageConfirmBtn")}
        </button>
      </div>
    </div>
  );
}
