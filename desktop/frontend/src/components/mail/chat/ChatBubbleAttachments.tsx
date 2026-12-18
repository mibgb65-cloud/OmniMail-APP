import { useState } from "react";
import { useChatAttachmentPreview } from "./useChatAttachmentPreview";
import { cachedImageSource, peekAttachment } from "../reader/attachmentPreview";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { resolveAttachmentVisual } from "./chatVisualHelpers";

export function ChatBubbleAttachments({ bubble }: { bubble: ChatBubble }) {
  const { t } = useI18n();
  const { toastStore } = useApp();
  const { preview, pending } = useChatAttachmentPreview(
    bubble.attachments,
    bubble.subject,
  );

  const [failed, setFailed] = useState<Set<string>>(() => new Set());
  if (bubble.attachments.length === 0) return null;

  return (
    <div
      className={`chat-bubble-attachments is-detached${bubble.direction === "out" ? " is-out" : " is-in"}`}
    >
      {bubble.attachments.map((att) => {
        const vis = resolveAttachmentVisual(att.kind, att.ext);
        const isPdf = vis.extLabel === "PDF";
        const src = cachedImageSource(att);
        if (src && !failed.has(src))
          return (
            <img
              key={att.id}
              src={src}
              alt={att.name}
              role="button"
              tabIndex={0}
              className="chat-image-thumb"
              loading="lazy"
              decoding="async"
              draggable={false}
              onError={() => setFailed((prev) => new Set(prev).add(src))}
              onPointerEnter={(event) => peekAttachment(event, att)}
              onClick={() => void preview(att)}
              onKeyDown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  void preview(att);
                }
              }}
            />
          );

        return (
          <div key={att.id} className="chat-att-card">
            <Button
              variant="plain"
              className="chat-att-card-main"
              title={t("chat.previewAttachment")}
              onPointerEnter={(event) => peekAttachment(event, att)}
              data-image={att.kind === "image" || undefined}
              aria-busy={pending === att.id || undefined}
              onClick={() => void preview(att)}
            >
              {isPdf ? (
                <span className="chat-att-icon-tile is-pdf" aria-hidden="true">
                  PDF
                </span>
              ) : (
                <span
                  className={`chat-att-icon-tile is-${vis.tone}`}
                  aria-hidden="true"
                >
                  <Icon name={vis.icon} size={15} />
                </span>
              )}
              <span className="chat-att-meta">
                <strong className="truncate">{att.name}</strong>
                <span>
                  {vis.extLabel} · {att.sizeText}
                </span>
              </span>
            </Button>
            <Button
              variant="plain"
              className="chat-att-save-btn"
              title={t("chat.saveAttachment")}
              aria-label={t("chat.saveAttachment")}
              onClick={() =>
                void mailApi.saveAttachmentAs(att.id).then((saved) => {
                  if (saved) {
                    toastStore?.pushToast({
                      tone: "success",
                      title: `${att.name} → ${saved}`,
                    });
                  }
                })
              }
            >
              <Icon name="download" size={13} />
            </Button>
          </div>
        );
      })}
    </div>
  );
}
