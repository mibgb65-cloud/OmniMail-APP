import * as MailService from "../../../bindings/omnimail/services/mailservice";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { notificationFolder } from "../../state/notificationMailAnchor";
import { openOriginalMailFromChat } from "../../state/openOriginalMailFromChat";
import type { FolderId } from "../../types/mail";
import { Icon } from "../common/Icon";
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
  const shortMsgId =
    event.messageId.length > 12
      ? `${event.messageId.slice(0, 10)}…`
      : event.messageId;

  return (
    <section className="cal-detail-card cal-source-mail-card">
      <header className="cal-row cal-source-mail-head">
        <h3>{t("calendar.sourceMail")}</h3>
        <code title={event.messageId}>{shortMsgId}</code>
      </header>
      {event.mailSubject && (
        <strong className="cal-source-subject">{event.mailSubject}</strong>
      )}
      {event.mailSnippet && (
        <p className="cal-source-snippet">{event.mailSnippet}</p>
      )}
      <div className="cal-source-actions">
        <button
          type="button"
          className="btn btn-sm cal-open-mail-btn"
          onClick={openSource}
        >
          <Icon name="external" size={12} />
          <span className="truncate">{t("calendar.openMail")}</span>
        </button>
        {chat && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={openChat}
          >
            <span className="truncate">{t("calendar.openChat")}</span>
          </button>
        )}
      </div>
    </section>
  );
}
