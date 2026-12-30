import type { LightboxImageItem } from "../../types/ui";
import type { AgentTurnAttachment } from "../../types/agent";
import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { uploadImageSrc } from "./references/targets";

function isImageAttachment(item: AgentTurnAttachment) {
  return item.isImage || item.mimeType.startsWith("image/");
}

export function AgentTurnAttachments({
  attachments,
}: {
  attachments?: AgentTurnAttachment[];
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const items = attachments ?? [];
  const images = items.filter(isImageAttachment);
  const files = items.filter((item) => !isImageAttachment(item));
  if (!items.length) return null;
  const open = (index: number) => {
    const lightbox: LightboxImageItem[] = images.map((item) => ({
      id: `upload-${item.id}`,
      src: uploadImageSrc(item.id),
      name: item.name,
      sourceLabel: t("omni.uploadedImageSource"),
    }));
    workspace.setOverlay({
      type: "image-lightbox",
      images: lightbox,
      initialIndex: index,
    });
  };
  return (
    <div className="agent-message-attachments">
      {!!images.length && (
        <div
          className="agent-upload-thumbs agent-message-images"
          role="list"
          aria-label={t("omni.uploadedImages")}
        >
          {images.map((item, index) => (
            <div className="agent-upload-thumb" role="listitem" key={item.id}>
              <Button
                variant="plain"
                className="agent-upload-thumb-open"
                aria-label={t("omni.previewImage", { name: item.name })}
                title={item.name}
                onClick={() => open(index)}
              >
                <img
                  src={uploadImageSrc(item.id)}
                  alt={item.name}
                  loading="lazy"
                  draggable={false}
                />
              </Button>
            </div>
          ))}
        </div>
      )}
      {!!files.length && (
        <div className="agent-message-files">
          {files.map((item) => (
            <span
              className="agent-message-file"
              key={item.id}
              title={item.name}
            >
              <Icon name="paperclip" size={13} />
              <span>{item.name}</span>
            </span>
          ))}
        </div>
      )}
    </div>
  );
}
