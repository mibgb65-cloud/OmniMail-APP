import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import type { LightboxImageItem } from "../../types/ui";
import { uploadImageSrc, type ReferenceOption } from "./references/targets";

export function AgentUploadImageThumbs({
  items,
  onRemove,
}: {
  items: ReferenceOption[];
  onRemove: (item: ReferenceOption) => void;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  if (!items.length) return null;
  const open = (index: number) => {
    const images: LightboxImageItem[] = items.map((item) => ({
      id: `upload-${item.id}`,
      src: uploadImageSrc(item.id),
      name: item.label,
      sourceLabel: t("omni.uploadedImageSource"),
    }));
    workspace.setOverlay({
      type: "image-lightbox",
      images,
      initialIndex: index,
    });
  };
  return (
    <div
      className="agent-upload-thumbs"
      role="list"
      aria-label={t("omni.uploadedImages")}
    >
      {items.map((item, index) => {
        const removeLabel = t("collab.remove", { name: item.label });
        const previewLabel = t("omni.previewImage", { name: item.label });
        return (
          <div className="agent-upload-thumb" role="listitem" key={item.id}>
            <Button
              variant="plain"
              className="agent-upload-thumb-open"
              aria-label={previewLabel}
              title={item.label}
              onClick={() => open(index)}
            >
              <img
                src={uploadImageSrc(item.id)}
                alt={item.label}
                loading="lazy"
                draggable={false}
              />
            </Button>
            <Button
              variant="plain"
              className="agent-upload-thumb-remove"
              aria-label={removeLabel}
              title={removeLabel}
              onClick={() => onRemove(item)}
            >
              <Icon name="x" size={12} />
            </Button>
          </div>
        );
      })}
    </div>
  );
}
