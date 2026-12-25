import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

import type { useMailQuestion } from "../reader/useMailQuestion";
export function AgentHandoff({
  mail,
  chat,
  disabled,
}: {
  mail: MailItem;
  chat: ReturnType<typeof useMailQuestion>;
  disabled: boolean;
}) {
  const { text: question, minimize } = chat;
  const { agentStore } = useApp();
  const { t } = useI18n();
  if (!agentStore?.references) return null;
  async function transfer() {
    if (
      agentStore.activeEngine !== "omni" &&
      !(await agentStore.setDefaultCliEngine("omni"))
    )
      return;
    agentStore.references.transfer(question, {
      kind: "mail",
      id: mail.id,
      label: mail.subject || t("common.noSubject"),
      accountId: mail.accountId,
    });
    minimize();
  }
  return (
    <Tooltip label={t("omni.transferHint")} placement="top">
      <Button
        variant="ghost"
        size="sm"
        className="mail-question-handoff"
        aria-label={t("omni.transfer")}
        disabled={disabled || !!agentStore.runningTurn}
        onClick={() => void transfer()}
      >
        <Icon name="collapseRight" size={15} />
        <span>{t("omni.transfer")}</span>
      </Button>
    </Tooltip>
  );
}
