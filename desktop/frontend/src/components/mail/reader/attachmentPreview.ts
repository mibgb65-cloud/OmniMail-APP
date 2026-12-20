import type { PointerEvent } from "react";
import type { AttachmentItem } from "../../../types/mail";
import { scheduleImagePeek } from "./imagePeek";

export function cachedImageSource(att: AttachmentItem) {
  if (att.kind !== "image" || att.status !== "ready") return "";
  // 缓存路径由本地附件服务提供，悬停不直接访问邮件内的外部地址。
  const preview = att.previewUrl?.trim();
  if (
    preview &&
    (/^\/omnimail-(?:cid|attachment)\//.test(preview) ||
      /^(?:blob:|data:image\/)/i.test(preview))
  )
    return preview;
  return att.id ? "/omnimail-attachment/" + encodeURIComponent(att.id) : "";
}

export function peekAttachment(
  event: PointerEvent<HTMLElement>,
  att: AttachmentItem,
) {
  if (event.pointerType !== "mouse" || event.buttons) return;
  const src = cachedImageSource(att);
  if (src) scheduleImagePeek(event.currentTarget, src);
}
