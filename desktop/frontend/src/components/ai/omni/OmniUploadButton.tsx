import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { useOmniUploads } from "./useOmniUploads";

export function OmniUploadButton({
  disabled,
  kind = "file",
}: {
  disabled?: boolean;
  kind?: "file" | "image";
}) {
  const { t } = useI18n();
  const uploads = useOmniUploads();
  const idleKey = kind === "image" ? "omni.uploadImage" : "omni.upload";
  const label = t(uploads.busy ? "omni.uploading" : idleKey);
  return (
    <Tooltip label={label} placement="top">
      <Button
        variant="plain"
        className={
          kind === "image"
            ? "agent-upload-btn agent-upload-btn-image"
            : "agent-upload-btn"
        }
        aria-label={label}
        disabled={Boolean(disabled) || uploads.busy}
        onClick={() =>
          void (kind === "image" ? uploads.pickImages() : uploads.pick())
        }
      >
        <Icon name={kind === "image" ? "image" : "paperclip"} size={16} />
      </Button>
    </Tooltip>
  );
}
