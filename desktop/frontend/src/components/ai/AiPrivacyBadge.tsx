import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { MailAiAction } from "../../types/mailAi";
import { resolveMailSensitiveBlock } from "../../state/sensitiveGuardState";
import { Icon } from "../common/Icon";
import { AiSensitiveOverrideBar } from "./AiSensitiveGuardCard";
import { mailAiScope } from "./aiPrivacyScope";

export function AiPrivacyBadge({
  action,
  direction,
}: {
  action: MailAiAction["kind"];
  direction?: string;
}) {
  const { lang } = useI18n();
  const { workspace, mailStore, aiStore } = useApp();
  const mail = mailStore.selectedMail;
  const { short: label } = mailAiScope(
    workspace.settings,
    lang,
    action,
    direction,
  );
  const title = [
    label,
    workspace.settings.aiModel || workspace.settings.aiProvider,
  ].join(" · ");
  const sensitiveBlock = resolveMailSensitiveBlock(
    mail,
    aiStore.sensitiveBlocks,
    lang,
  );
  const showOverrideBar =
    Boolean(mail) &&
    sensitiveBlock?.tier !== "hard" &&
    aiStore.overriddenSensitiveIds.has(mail?.id ?? "");

  return (
    <div className="ai-privacy-wrap">
      <Button
        variant="plain"
        className="ai-privacy-pill"
        title={title}
        aria-label={title}
        onClick={() =>
          workspace.setOverlay({
            type: "settings",
            tab: "ai",
            aiSection: "sharing",
          })
        }
      >
        <span className="row" style={{ gap: 6, minWidth: 0 }}>
          <Icon name="shield" size={13} />
          <span className="truncate">{label}</span>
        </span>
        <Icon name="chevronRight" size={12} />
      </Button>
      {showOverrideBar && mail && (
        <AiSensitiveOverrideBar
          onRevoke={() => aiStore.revokeSensitiveOverride(mail.id)}
        />
      )}
    </div>
  );
}
