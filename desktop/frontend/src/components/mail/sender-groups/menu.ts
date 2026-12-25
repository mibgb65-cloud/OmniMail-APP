import type { AppContextValue } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import {
  senderKey,
  senderOf,
  supportsSenderGroups,
  validSender,
} from "../../../state/senderGroups";
import type { ActionMenuEntry } from "../../common/ActionMenu";
import type { useI18n } from "../../../i18n";

export function senderMenu(
  mail: MailItem,
  { mailStore, toastStore }: AppContextValue,
  t: ReturnType<typeof useI18n>["t"],
): ActionMenuEntry[] {
  const groups = mailStore.senderGroups;
  if (!groups || !supportsSenderGroups(mailStore.activeFolder)) return [];
  const sender = senderOf(mail);
  const grouped =
    Boolean(mail.senderGroup) ||
    groups.rules.some((rule) => senderKey(rule) === senderKey(sender));
  const actions: ActionMenuEntry[] = [];
  if (mail.senderGroup)
    actions.push({
      label: t("folders.openGroup"),
      icon: "mail",
      onSelect: () => groups.open(mail),
    });
  actions.push({
    label: t(grouped ? "folders.ungroupSender" : "folders.groupSender"),
    icon: "users",
    disabled:
      groups.busy || groups.failed || (!grouped && !validSender(sender)),
    onSelect: async () => {
      try {
        if (await groups.save(sender, !grouped))
          toastStore.pushToast({
            tone: "info",
            title: t(grouped ? "folders.ungrouped" : "folders.grouped", {
              sender: sender.name || sender.email,
            }),
          });
      } catch {
        toastStore.pushToast({ tone: "danger", title: t("folders.notSaved") });
      }
    },
  });
  return actions;
}
