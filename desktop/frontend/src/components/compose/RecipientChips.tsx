import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { isValidRecipientToken } from "../../utils/replyTarget";
import { Button } from "../ui/button";

export function RecipientChips({
  values,
  onChange,
}: {
  values: string[];
  onChange: (next: string[]) => void;
}) {
  const { t } = useI18n();
  return values.map((token) => {
    const invalid = !isValidRecipientToken(token);
    return (
      <Tooltip
        key={token}
        label={invalid ? t("compose.invalidEmailTip") : token}
        placement="top"
      >
        <span className={invalid ? "recipient-chip invalid" : "recipient-chip"}>
          <span className="recipient-chip-text">{token}</span>
          <Button
            variant="plain"
            aria-label={t("compose.removeRecipientAria", { token })}
            onClick={() => onChange(values.filter((v) => v !== token))}
          >
            <Icon name="x" size={12} />
          </Button>
        </span>
      </Tooltip>
    );
  });
}
