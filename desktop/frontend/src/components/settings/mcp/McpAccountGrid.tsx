import { useI18n } from "../../../i18n";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { Checkbox } from "../../common/Checkbox";
import type { McpKeyAccount } from "./McpKeyAccountFields";
import "./mcpKeyAccountPicker.css";

export function McpAccountGrid({
  accounts,
  selected,
  disabled,
  onChange,
}: {
  accounts: McpKeyAccount[];
  selected: string[];
  disabled: boolean;
  onChange: (ids: string[]) => void;
}) {
  const { lang } = useI18n();
  const selectedIds = new Set(selected);
  return (
    <div className="mcp-accounts-grid">
      {accounts.map((account) => {
        const { id, email } = account;
        const checked = selectedIds.has(id);
        const title = resolveSidebarAccountTitle(account, lang);
        return (
          <div
            key={id}
            className={`mcp-account-cell${checked ? " is-checked" : ""}`}
          >
            <Checkbox
              ariaLabel={email}
              checked={checked}
              disabled={disabled}
              size="sm"
              onChange={(on) =>
                onChange(
                  on
                    ? [...selected, id]
                    : selected.filter((value) => value !== id),
                )
              }
            >
              <span className="mcp-account-label" title={email}>
                <span className="mcp-account-text">
                  {title !== email && (
                    <strong className="truncate">{title}</strong>
                  )}
                  <span className="truncate mcp-account-email">{email}</span>
                </span>
              </span>
            </Checkbox>
          </div>
        );
      })}
    </div>
  );
}
