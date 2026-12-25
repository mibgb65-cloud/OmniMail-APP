import { useI18n } from "../../../i18n";
import { SettingDescription } from "../SettingDescription";
import { Button } from "../../ui/button";
import { workflowFor } from "./events";
import { newTask, type Task } from "./tasks";

export function TaskTemplates({
  busy,
  edit,
}: {
  busy: boolean;
  edit: (task: Task) => void;
}) {
  const { t } = useI18n();
  const templates: { note: string; task: Task }[] = [
    {
      note: t("workflow.followNote"),
      task: {
        ...newTask(),
        name: t("workflow.followName"),
        workflow: {
          ...workflowFor("await_me"),
          minutes: undefined,
          workdays: 1,
          skipAutomatic: true,
          conditions: [{ field: "direct", operator: "equals", value: "true" }],
          actions: [
            { type: "star" },
            { type: "notify", target: t("workflow.followName") },
          ],
        },
      },
    },
    {
      note: t("workflow.attachmentNote"),
      task: {
        ...newTask(),
        name: t("workflow.attachmentName"),
        workflow: {
          ...workflowFor("before_send"),
          conditions: [
            {
              field: "body",
              operator: "contains_any",
              value: t("workflow.attachmentKeywords"),
            },
            { field: "has_attachment", operator: "equals", value: "false" },
          ],
          actions: [
            { type: "confirm", target: t("workflow.attachmentQuestion") },
          ],
        },
      },
    },
    {
      note: t("workflow.inquiryNote"),
      task: {
        ...newTask(),
        name: t("workflow.inquiryName"),
        prompt: t("automation.replyPrompt"),
        workflow: {
          ...workflowFor("received"),
          skipAutomatic: true,
          conditions: [
            {
              field: "subject",
              operator: "contains_any",
              value: t("workflow.inquiryWords"),
            },
          ],
          exclude: [{ field: "cc_only", operator: "equals", value: "true" }],
        },
      },
    },
    { note: t("automation.briefNote"), task: newTask("brief") },
  ];
  return (
    <>
      {templates.map(({ task, note }) => (
        <div className="settings-row automation-template" key={task.name}>
          <SettingDescription heading={task.name} desc={note} />
          <Button
            variant="secondary"
            size="sm"
            disabled={busy}
            aria-label={t("automation.useTemplate") + " · " + task.name}
            onClick={() => edit(task)}
          >
            {t("automation.useTemplate")}
          </Button>
        </div>
      ))}
    </>
  );
}
