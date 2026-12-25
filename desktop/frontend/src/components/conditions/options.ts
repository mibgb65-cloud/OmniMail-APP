import { useApp } from "../../state/AppContext";
import { useI18n, type Messages } from "../../i18n";
import { folderPath } from "../../state/cloudFolders";
import { sameGroup, useContactGroups } from "../contacts/contactViews";
import type { CustomSelectOption } from "../common/CustomSelect";
import { flags } from "./fields";

type Label = keyof Messages["conditionUi"];
export function useOptions() {
  const { workspace, mailStore } = useApp();
  const { t } = useI18n();
  const groups = useContactGroups();
  function choice(label: Label, value: string = label) {
    return { value, label: t(`conditionUi.${label}`) };
  }
  function options(
    field: string,
    accounts?: string[],
  ): CustomSelectOption[] | undefined {
    if (flags.includes(field))
      return [choice("yes", "true"), choice("no", "false")];
    switch (field) {
      case "label":
        return (mailStore?.labels ?? []).map((l) => ({
          value: l.id,
          label: l.name,
        }));
      case "rule":
        return workspace.rules.map((r) => ({
          value: r.id,
          label: r.name,
          hint: r.enabled ? undefined : t("automation.paused"),
        }));
      case "account":
        return workspace.accounts.map((a) => ({ value: a.id, label: a.email }));
      case "contact_group":
      case "recipient_group":
      case "contactGroup":
        return groups.map((g) => ({ label: g.name, value: g.name }));
      case "contact":
        return (workspace.contacts ?? []).map((c) => ({
          value: c.id,
          label: c.name || c.email,
          sublabel: c.email,
        }));
      case "move":
      case "folder": {
        const folders = (workspace.folders ?? []).filter(
          (f) =>
            f.selectable &&
            f.present &&
            (!accounts?.length || accounts.includes(f.accountId)),
        );
        const result: CustomSelectOption[] = [
          choice("inbox"),
          { value: "archive", label: t("sidebar.archive") },
        ];
        if (field === "folder")
          result.push(
            { value: "sent", label: t("sidebar.sent") },
            { value: "snoozed", label: t("sidebar.snoozed") },
          );
        if (field === "folder" || accounts?.length === 1)
          result.push(
            ...folders.map((f) => ({
              value: f.id,
              label: folderPath(f),
              sublabel: workspace.accounts.find((a) => a.id === f.accountId)
                ?.email,
            })),
          );
        return result;
      }
      case "security":
        return [choice("warning"), choice("danger")];
      case "when":
        return [choice("business"), choice("off_hours"), choice("weekend")];
      case "kind":
        return [
          choice("personal"),
          choice("marketing"),
          choice("automated"),
          choice("meeting"),
        ];
      case "direction":
        return [choice("incoming", "in"), choice("outgoing", "out")];
      case "rsvp":
        return [
          choice("accepted"),
          choice("tentative"),
          choice("declined"),
          choice("pending"),
          choice("organizer"),
        ];
      case "draft_mode":
        return [
          choice("new"),
          choice("reply"),
          choice("replyAll", "reply-all"),
          choice("forward"),
          choice("automatic"),
        ];
      case "weekday":
        return t("automation.week")
          .split(",")
          .map((label, i) => ({ label, value: String(i) }));
      case "changed_value":
        return [choice("created"), choice("changed"), choice("deleted")];
    }
  }
  return options;
}

export function withPlaceholder(
  options: CustomSelectOption[],
  value: string,
  prompt: string,
  missing: string,
  field?: string,
) {
  if (options.some((o) => String(o.value) === value)) return options;
  // 旧规则和任务保存的分组名可能仍是合并前的拼写。显示目录中的新名称，保留原配置值。
  if (
    value &&
    (field === "contact_group" ||
      field === "recipient_group" ||
      field === "contactGroup")
  ) {
    const group = options.find((o) => sameGroup(String(o.value), value));
    if (group) return options.map((o) => (o === group ? { ...o, value } : o));
  }
  return [{ value: "", label: value ? missing : prompt }, ...options];
}
