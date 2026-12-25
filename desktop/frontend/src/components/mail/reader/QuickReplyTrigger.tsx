import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { Button } from "../../ui/button";
import { resolveQuickReplyIdentity } from "./useQuickReplyPillLayout";

export interface QuickReplyTriggerProps {
  mail: MailItem;
  onExpand: () => void;
}

export function QuickReplyTrigger({ mail, onExpand }: QuickReplyTriggerProps) {
  const { lang, t } = useI18n();
  const { workspace } = useApp();
  const account =
    workspace.accounts.find((a) => a.id === mail.accountId) ??
    workspace.accounts[0];
  const identity = resolveQuickReplyIdentity(account, lang);
  const tooltip = t("reader.quickReplyCollapsedHeader", {
    sender: mail.senderName,
    account: identity.collapsedAccountText,
  });

  return (
    <Tooltip label={tooltip} placement="top">
      <Button
        variant="secondary"
        size="sm"
        className="quick-reply-trigger-btn"
        data-quick-reply-trigger=""
        aria-expanded={false}
        onClick={onExpand}
      >
        <Icon name="reply" size={14} />
        <span>{t("reader.quickReplyBtn")}</span>
      </Button>
    </Tooltip>
  );
}
