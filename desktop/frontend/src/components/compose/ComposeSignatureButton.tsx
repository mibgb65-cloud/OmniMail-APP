import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import {
  hasAccountSignature,
  hasComposeSignatureBlock,
  toggleDraftSignature,
} from "./composeSignature";

export function ComposeSignatureButton({ aiBusy }: { aiBusy?: boolean }) {
  const { workspace, composeStore, toastStore } = useApp();
  const { t } = useI18n();
  const draft = composeStore.draft;
  if (!draft) return null;

  const activeAccount = workspace.accounts.find(
    (a) => a.id === draft.accountId,
  );
  const hasSigBlock = hasComposeSignatureBlock(draft.bodyHtml);
  const label = t(
    hasSigBlock ? "compose.removeSignatureTip" : "compose.insertSignatureTip",
  );

  const handleClick = () => {
    if (aiBusy) return;
    if (!hasSigBlock && !hasAccountSignature(activeAccount)) {
      toastStore.pushToast({
        tone: "info",
        title: t("compose.noSignatureConfigured"),
      });
      return;
    }
    const res = toggleDraftSignature(draft.body, draft.bodyHtml, activeAccount);
    if (res.action !== "empty") {
      composeStore.updateDraft({ body: res.body, bodyHtml: res.bodyHtml });
    }
  };

  return (
    <Tooltip label={label}>
      <Button
        variant="plain"
        disabled={aiBusy}
        className={`compose-fmt-btn${hasSigBlock ? " active" : ""}`}
        aria-label={label}
        aria-pressed={hasSigBlock}
        onMouseDown={(e) => e.preventDefault()}
        onClick={handleClick}
      >
        <Icon name="pen" size={14} />
      </Button>
    </Tooltip>
  );
}
