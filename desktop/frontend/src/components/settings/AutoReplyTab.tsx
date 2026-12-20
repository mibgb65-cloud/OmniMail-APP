import { SettingsGroup } from "./SettingsGroup";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useReplySettings } from "./useReplySettings";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { AsyncActionButton } from "../common/AsyncActionButton";
import { CustomSelect } from "../common/CustomSelect";
import { DateTimePicker } from "../common/DateTimePicker";
import { ProviderIcon } from "../common/ProviderIcon";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";
import { SwitchRow } from "./SwitchRow";

export function AutoReplyTab() {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  const {
    ar,
    expanded,
    setExpanded,
    saveStatus,
    updateAutoReply,
    toggle,
    save,
    error,
    dirty,
    resetStatus,
  } = useReplySettings();
  return (
    <>
      <div className="settings-card">
        <SwitchRow
          heading={t("settings.autoReplyEnableTitle")}
          desc={t("settings.autoReplyEnableDesc")}
          checked={ar.enabled}
          disabled={saveStatus === "loading"}
          onChange={toggle}
        />
      </div>
      {error && (
        <div role="alert" className="settings-form-error">
          {error}
        </div>
      )}
      <SettingsGroup
        title={t("settings.replyDetails")}
        open={expanded}
        onOpenChange={setExpanded}
        icon="clock"
        summary={
          dirty
            ? t("settings.unsavedSettings")
            : ar.enabled
              ? ar.endTime
              : undefined
        }
      >
        <fieldset className="reply-fields" disabled={saveStatus === "loading"}>
          <div className="settings-row">
            <span className="settings-field-title">
              {t("settings.autoReplyAccountLabel")}
            </span>
            <CustomSelect
              showSublabelInTrigger
              minMenuWidth={280}
              value={ar.accountId || "all"}
              ariaLabel={t("settings.autoReplyAccountAria")}
              options={[
                { value: "all", label: t("settings.allMailboxes") },
                ...(ar.accountId &&
                ar.accountId !== "all" &&
                !workspace.accounts.some((a) => a.id === ar.accountId)
                  ? [
                      {
                        value: ar.accountId,
                        label: t("topbar.autoReplyMissingAccount"),
                      },
                    ]
                  : []),
                ...workspace.accounts.map((acc) => ({
                  value: acc.id,
                  label: resolveSidebarAccountTitle(acc, lang),
                  sublabel: acc.email,
                  icon: <ProviderIcon provider={acc.provider} size={18} />,
                })),
              ]}
              onChange={(val) => updateAutoReply({ accountId: val })}
            />
          </div>
          <div className="settings-row">
            <span className="settings-field-title">
              {t("settings.autoReplyCountLabel")}
            </span>
            <span className="text-sm text-muted">
              {t("settings.autoReplyCountText", { count: ar.repliedCount })}
            </span>
          </div>
          <div className="settings-row">
            <span className="settings-field-title">
              {t("settings.autoReplyStartLabel")}
            </span>
            <DateTimePicker
              value={
                ar.startTime.length === 10
                  ? ar.startTime + " 00:00"
                  : ar.startTime
              }
              onChange={(val) => updateAutoReply({ startTime: val })}
              ariaLabel={t("settings.autoReplyStartAria")}
            />
          </div>
          <div className="settings-row">
            <span className="settings-field-title">
              {t("settings.autoReplyEndLabel")}
            </span>
            <DateTimePicker
              value={
                ar.endTime.length === 10 ? ar.endTime + " 23:59" : ar.endTime
              }
              onChange={(val) => updateAutoReply({ endTime: val })}
              ariaLabel={t("settings.autoReplyEndAria")}
            />
          </div>
          <SettingsGroup title={t("settings.replyScope")} icon="shield">
            <SwitchRow
              heading={t("settings.autoReplyContactsOnlyTitle")}
              desc={t("settings.autoReplyContactsOnlyDesc")}
              checked={ar.contactsAndSameDomainOnly}
              onChange={(v) =>
                updateAutoReply({ contactsAndSameDomainOnly: v })
              }
            />
            <SwitchRow
              heading={t("settings.autoReplyLimit4dTitle")}
              desc={t("settings.autoReplyLimit4dDesc")}
              checked={ar.limitOncePer4Days}
              onChange={(v) => updateAutoReply({ limitOncePer4Days: v })}
            />
          </SettingsGroup>
          <div className="settings-field">
            <Label
              className="settings-field-title"
              htmlFor="auto-reply-subject"
            >
              {t("settings.autoReplySubjectLabel")}
            </Label>
            <Input
              id="auto-reply-subject"
              value={ar.subject}
              placeholder={t("settings.autoReplySubjectHint")}
              onChange={(e) => updateAutoReply({ subject: e.target.value })}
            />
          </div>
          <div className="settings-field">
            <Label className="settings-field-title" htmlFor="auto-reply-body">
              {t("settings.autoReplyBodyLabel")}
            </Label>
            <FadeTextarea
              id="auto-reply-body"
              aria-label={t("settings.autoReplyBodyLabel")}
              className="textarea"
              rows={4}
              value={ar.body}
              placeholder={t("settings.autoReplyBodyHint")}
              onChange={(e) => updateAutoReply({ body: e.target.value })}
            />
          </div>
        </fieldset>
        <div className="settings-actions settings-save-bar">
          <AsyncActionButton
            disabled={!dirty || saveStatus === "loading"}
            size="sm"
            status={saveStatus}
            idleLabel={t("settings.autoReplySaveIdle")}
            loadingLabel={t("settings.autoReplySaveLoading")}
            successLabel={t("settings.autoReplySaveSuccess")}
            errorLabel={t("settings.saveIdentityError")}
            successHoldMs={900}
            onSuccessHoldEnd={resetStatus}
            onClick={() => void save()}
          />
        </div>
      </SettingsGroup>
    </>
  );
}
