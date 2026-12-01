import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";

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
          {bubble.attachments.map((att) => (
            <div key={att.id} className="chat-att-card">
              <span className={`chat-att-ext is-${att.kind}`}>
                {(att.ext || att.kind || "FILE")
                  .replace(/^\./, "")
                  .toUpperCase()}
              </span>
              <div className="chat-att-meta">
                <strong className="truncate">{att.name}</strong>
                <span>{att.sizeText}</span>
              </div>
              <div className="chat-att-actions">
                <button
                  type="button"
                  className="chat-att-btn"
                  onClick={() => void mailApi.openAttachment(att.id)}
                >
                  {t("chat.previewAttachment")}
                </button>
                <button
                  type="button"
                  className="chat-att-btn"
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
                  {t("chat.saveAttachment")}
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </>
  );
}
