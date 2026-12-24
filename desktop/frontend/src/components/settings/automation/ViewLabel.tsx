import { useI18n } from "../../../i18n";
import type { MailSearchQuery } from "../../../../bindings/omnimail/internal/search/models";
import { useOptions } from "../../conditions/options";
import { SettingDescription } from "../SettingDescription";
export function ViewLabel({ view }: { view: MailSearchQuery }) {
  const { t, lang } = useI18n();
  const options = useOptions();
  function name(field: string, id: string) {
    return (
      options(field)?.find((o) => o.value === id)?.label ??
      t("conditionUi.missing")
    );
  }
  const parts = [
    view.keyword,
    view.exactSender &&
      [view.exactSender.name, view.exactSender.email].filter(Boolean).join(" "),
    view.from && t("conditionFields.sender") + " " + view.from,
    view.to && t("conditionFields.recipient") + " " + view.to,
    view.folder &&
      view.folder !== "all" &&
      (view.folder === "starred"
        ? t("sidebar.starred")
        : name("folder", view.folder)),
    ...(view.accountIds ?? []).map((id) => name("account", id)),
    ...(view.labelIds ?? []).map((id) => name("label", id)),
    view.tab === "unread" && t("conditionFields.unread"),
    view.tab === "starred" && t("sidebar.starred"),
    (view.tab === "attachments" || view.hasAttachment) &&
      t("conditionFields.has_attachment"),
    view.tab !== "attachments" &&
      view.hasAttachment === false &&
      t("workflow.noAttachment"),
    view.dateFrom && new Date(view.dateFrom).toLocaleDateString(lang),
    view.dateTo && new Date(view.dateTo).toLocaleDateString(lang),
  ];
  return (
    <SettingDescription
      heading={t("workflow.viewFilter")}
      desc={parts.filter(Boolean).join(" · ") || t("workflow.viewAll")}
    />
  );
}
