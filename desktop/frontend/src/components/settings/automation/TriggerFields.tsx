import { Label } from "../../ui/label";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { CustomSelect } from "../../common/CustomSelect";
import { DateTimePicker } from "../../common/DateTimePicker";
import { ProviderIcon } from "../../common/ProviderIcon";
import { Input } from "../../ui/input";
import { isEligibleMcpAccount } from "../mcp/McpKeyAccountFields";
import { schedules, type Task } from "./tasks";

type Props = { task: Task; patch: (fields: Partial<Task>) => void };

export function MailTrigger({ task, patch }: Props) {
  const { workspace } = useApp();
  const { t, lang } = useI18n();
  const accounts = workspace.accounts.filter(
    (a) =>
      isEligibleMcpAccount(a) &&
      a.provider !== "local-archive" &&
      a.provider !== "workbuddy",
  );
  const missing =
    task.accountId && !accounts.some((a) => a.id === task.accountId);
  return (
    <>
      <Label className="settings-row">
        <span className="settings-field-title">{t("automation.sender")}</span>
        <Input
          value={task.sender}
          onChange={(e) => patch({ sender: e.target.value })}
          placeholder={t("automation.senderHint")}
          autoComplete="off"
          spellCheck={false}
          maxLength={320}
        />
      </Label>
      <div className="settings-row">
        <span className="settings-field-title">{t("automation.account")}</span>
        <CustomSelect
          showSublabelInTrigger
          value={task.accountId}
          ariaLabel={t("automation.account")}
          onChange={(accountId) => patch({ accountId })}
          options={[
            { value: "", label: t("automation.all") },
            ...accounts.map((a) => ({
              value: a.id,
              label: resolveSidebarAccountTitle(a, lang),
              sublabel: a.email,
              icon: <ProviderIcon provider={a.provider} size={16} />,
            })),
          ]}
        />
      </div>
      {missing && (
        <small className="settings-form-error" role="alert">
          {t("automation.removed")}
        </small>
      )}
      <Label className="settings-row">
        <span className="settings-field-title">{t("automation.subject")}</span>
        <Input
          maxLength={200}
          value={task.subject}
          placeholder={t("automation.optional")}
          onChange={(e) => patch({ subject: e.target.value })}
        />
      </Label>
    </>
  );
}

export function TimeTrigger({ task, patch }: Props) {
  const { t } = useI18n();
  return (
    <>
      <div className="settings-row">
        <span className="settings-field-title">
          {t("automation.frequency")}
        </span>
        <CustomSelect
          value={task.cadence}
          ariaLabel={t("automation.frequency")}
          onChange={(cadence) => patch({ cadence })}
          options={schedules.map((value) => ({
            value,
            label: t(`automation.${value}`),
          }))}
        />
      </div>
      {task.cadence === "weekly" && (
        <div className="settings-row">
          <span className="settings-field-title">{t("automation.day")}</span>
          <CustomSelect
            value={task.weekday}
            ariaLabel={t("automation.day")}
            onChange={(day) => patch({ weekday: Number(day) })}
            options={t("automation.week")
              .split(",")
              .map((label, value) => ({ label, value }))}
          />
        </div>
      )}
      {task.cadence === "once" && (
        <div className="settings-row">
          <span className="settings-field-title">{t("automation.date")}</span>
          <DateTimePicker
            mode="date"
            ariaLabel={t("automation.date")}
            value={task.localDate}
            onChange={(localDate) => patch({ localDate })}
          />
        </div>
      )}
      <Label className="settings-row">
        <span className="settings-field-title">{t("common.timeLabel")}</span>
        <Input
          type="time"
          value={task.localTime}
          onChange={(e) => patch({ localTime: e.target.value })}
        />
      </Label>
    </>
  );
}
