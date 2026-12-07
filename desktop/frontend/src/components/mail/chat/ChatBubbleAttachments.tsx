import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { resolveAttachmentVisual } from "./chatVisualHelpers";

export function ChatBubbleAttachments({ bubble }: { bubble: ChatBubble }) {
  const { t } = useI18n();
  const { toastStore } = useApp();

  if (bubble.attachments.length === 0) return null;

  return (
    <div
      className={`chat-bubble-attachments is-detached${bubble.direction === "out" ? " is-out" : " is-in"}`}
    >
      {bubble.attachments.map((att) => {
        const vis = resolveAttachmentVisual(att.kind, att.ext);
        const isPdf = vis.extLabel === "PDF";
        const showThumb = vis.tone === "image" && Boolean(att.previewUrl);

        return (
          <div key={att.id} className="chat-att-card">
            <button
              type="button"
              className="chat-att-card-main"
              title={t("chat.previewAttachment")}
              onClick={() => void mailApi.openAttachment(att.id)}
            >
              {showThumb ? (
                <img
                  src={att.previewUrl}
                  alt=""
                  className="chat-att-thumb"
                  loading="lazy"
                />
              ) : isPdf ? (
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
            </button>
            <button
              type="button"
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
            </button>
          </div>
        );
      })}
    </div>
  );
}
