import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { resolveAttachmentVisual } from "./chatVisualHelpers";

export function ChatBubbleAttachments({ bubble }: { bubble: ChatBubble }) {
  const { t } = useI18n();
  const { toastStore } = useApp();

  return (
    <>
      {bubble.securityWarning && (
        <div
          className={`chat-bubble-sec-banner is-${bubble.securityWarning.level}`}
          role="alert"
        >
          <Icon name="shieldWarning" size={14} />
          <div>
            <strong>{bubble.securityWarning.title}</strong>
            <p>{bubble.securityWarning.detail}</p>
          </div>
        </div>
      )}

      {bubble.attachments.length > 0 && (
        <div className="chat-bubble-attachments">
          {bubble.attachments.map((att) => {
            const vis = resolveAttachmentVisual(att.kind, att.ext);
            return (
              <div key={att.id} className="chat-att-card">
                <span
                  className={`chat-att-icon-tile is-${vis.tone}`}
                  aria-hidden="true"
                >
                  <Icon name={vis.icon} size={17} />
                </span>
                <div className="chat-att-meta">
                  <strong className="truncate">{att.name}</strong>
                  <span>
                    {vis.extLabel} · {att.sizeText}
                  </span>
                </div>
                <div className="chat-att-actions">
                  <button
                    type="button"
                    className="chat-att-icon-btn"
                    title={t("chat.previewAttachment")}
                    aria-label={t("chat.previewAttachment")}
                    onClick={() => void mailApi.openAttachment(att.id)}
                  >
                    <Icon name="eye" size={14} />
                  </button>
                  <button
                    type="button"
                    className="chat-att-icon-btn"
                    title={t("chat.saveAttachment")}
                    aria-label={t("chat.saveAttachment")}
                    onClick={() =>
                      void mailApi.saveAttachmentAs(att.id).then((saved) => {
                        if (saved) {
                          toastStore.pushToast({
                            tone: "success",
                            title: `${att.name} → ${saved}`,
                          });
                        }
                      })
                    }
                  >
                    <Icon name="download" size={14} />
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </>
  );
}
