import * as MailService from "../../../bindings/omnimail/services/mailservice";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { notificationFolder } from "../../state/notificationMailAnchor";
import { openOriginalMailFromChat } from "../../state/openOriginalMailFromChat";
import type { FolderId } from "../../types/mail";
import type { CalendarEvent } from "./calendarEvents";

export function CalendarSourceMail({
  event,
  onError,
}: {
  event: CalendarEvent;
  onError: (error: unknown) => void;
}) {
  const { t } = useI18n();
  const { workspace, mailStore } = useApp();
  const chat = useOptionalChatView();
  const openSource = () => {
    void openOriginalMailFromChat({
      target: { id: event.messageId, accountId: event.accountId },
      mailStore,
      setViewMode: chat?.setViewMode ?? (() => undefined),
      setScreen: workspace.setScreen,
      setCompactView: workspace.setCompactView,
    }).catch(onError);
  };
  const openChat = () => {
    if (!chat) return;
    void MailService.ResolveMailConversation(event.messageId)
      .then((anchor) => {
        mailStore.setAccountFilter(null);
        mailStore.setSearchQuery("");
        mailStore.selectFolder(notificationFolder(anchor.folder as FolderId));
        chat.setActiveTab(
          anchor.kind === "group" || anchor.kind === "automated"
            ? anchor.kind
            : "direct",
        );
        chat.openConversation(anchor.peerKey);
        chat.setViewMode("chat");
        workspace.setScreen("mail");
      })
      .catch(onError);
  };
  return (
    <section className="cal-detail-card">
      <h3>{t("calendar.sourceMail")}</h3>
      <p>{event.mailSubject}</p>
      <p className="text-muted">{event.mailSnippet}</p>
      <div className="cal-action-group">
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          onClick={openSource}
        >
          {t("calendar.openMail")}
        </button>
        {chat && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={openChat}
          >
            {t("calendar.openChat")}
          </button>
        )}
      </div>
    </section>
  );
}
