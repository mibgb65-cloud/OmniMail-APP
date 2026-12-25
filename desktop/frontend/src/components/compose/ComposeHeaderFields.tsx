import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isLocalArchiveAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { CustomSelect } from "../common/CustomSelect";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { syncDraftSignatureForAccount } from "./composeSignature";
import { RecipientInputRow } from "./RecipientInputRow";

export function ComposeHeaderFields({
  onEditSchedule,
}: {
  onEditSchedule: () => void;
}) {
  const { workspace, composeStore, toastStore } = useApp();
  const { lang, t, formatTime } = useI18n();
  const draft = composeStore.draft;
  if (!draft) return null;

  const sendableAccounts = workspace.accounts.filter(
    (acc) => !isLocalArchiveAccount(acc) || acc.id === draft.accountId,
  );
  const senderOptions = sendableAccounts.length
    ? sendableAccounts.map((acc) => ({
        value: acc.id,
        label:
          resolveSidebarAccountTitle(acc, lang) || t("topbar.accountFallback"),
        sublabel: acc.email,
        icon: <ProviderIcon provider={acc.provider} size={18} />,
      }))
    : [{ value: draft.accountId, label: t("toasts.defaultMailboxFallback") }];

  const unlockSender = () => {
    composeStore.updateDraft({ lockedAccount: false, unlockIdentity: true });
    toastStore.pushToast({
      tone: "info",
      title: t("toasts.unlockedIdentityTemp"),
    });
  };

  const handleSenderChange = (nextAccountId: string) => {
    if (nextAccountId === draft.accountId) return;
    if (!workspace.settings.autoAppendSignature) {
      composeStore.updateDraft({ accountId: nextAccountId });
      return;
    }
    const nextAcc = workspace.accounts.find((a) => a.id === nextAccountId);
    const synced = syncDraftSignatureForAccount(
      draft.body,
      draft.bodyHtml,
      nextAcc,
    );
    composeStore.updateDraft({
      accountId: nextAccountId,
      ...(synced.changed
        ? { body: synced.body, bodyHtml: synced.bodyHtml }
        : {}),
    });
  };

  return (
    <>
      <div className="compose-row compose-sender">
        <span className="compose-row-label">{t("compose.fromLabel")}</span>
        <div className="row" style={{ flex: 1, minWidth: 0, gap: 6 }}>
          <CustomSelect
            compact
            showSublabelInTrigger
            value={draft.accountId}
            disabled={draft.lockedAccount}
            ariaLabel={t("compose.selectSenderAria")}
            minMenuWidth={300}
            style={{ flex: 1, maxWidth: 420 }}
            onChange={handleSenderChange}
            options={senderOptions}
          />
          {draft.lockedAccount && (
            <div className="row compose-identity-lock">
              <Badge variant="accent">
                <Icon name="lock" size={12} />{" "}
                {t("compose.lockedOriginalAccount")}
              </Badge>
              <Button variant="ghost" size="sm" onClick={unlockSender}>
                {t("compose.unlockTemporarily")}
              </Button>
            </div>
          )}
        </div>
        <Button
          variant="ghost"
          size="sm"
          onClick={() =>
            composeStore.updateDraft({ showCcBcc: !draft.showCcBcc })
          }
        >
          {draft.showCcBcc ? t("compose.hideCcBcc") : t("compose.showCcBcc")}
        </Button>
      </div>

      <RecipientInputRow
        field="to"
        label={t("compose.toLabel")}
        values={draft.to}
        contacts={workspace.contacts}
        onChange={(next) => composeStore.updateDraft({ to: next })}
      />

      {draft.showCcBcc &&
        (["cc", "bcc"] as const).map((field) => (
          <RecipientInputRow
            key={field}
            field={field}
            label={t(field === "cc" ? "compose.ccLabel" : "compose.bccLabel")}
            values={draft[field]}
            contacts={workspace.contacts}
            onChange={(next) => composeStore.updateDraft({ [field]: next })}
          />
        ))}

      <div className="compose-row">
        <span className="compose-row-label">{t("compose.subjectLabel")}</span>
        <Input
          variant="plain"
          type="text"
          value={draft.subject}
          onChange={(e) =>
            composeStore.updateDraft({ subject: e.target.value })
          }
          placeholder={t("compose.subjectPlaceholder")}
          className="compose-subject"
        />
        {draft.scheduledAt && (
          <Badge variant="accent" asChild>
            <Button
              variant="plain"
              onClick={onEditSchedule}
              title={t("compose.editSchedule")}
            >
              {t("compose.scheduledBadge", {
                time: formatTime(draft.scheduledAt),
              })}
              <Icon name="chevronDown" size={12} />
            </Button>
          </Badge>
        )}
      </div>
    </>
  );
}
