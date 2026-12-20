import type { Dispatch, SetStateAction } from "react";
import type { McpScope } from "../../../types/mcp";
import { Checkbox } from "../../common/Checkbox";
import { useI18n } from "../../../i18n";
export function QuickScopes({
  scopes,
  setScopes,
  locked,
}: {
  scopes: McpScope[];
  setScopes: Dispatch<SetStateAction<McpScope[]>>;
  locked: boolean;
}) {
  const { t } = useI18n();
  return (
    <div
      className="settings-checks quick-scopes"
      role="group"
      aria-label={t("codexUi.permission")}
    >
      <span className="settings-field-title">{t("codexUi.permission")}</span>
      {(
        [
          ["read_meta", "meta"],
          ["read_body", "body"],
          ["read_attachments", "attachments"],
          ["write_draft", "draft"],
          ["send_mail", "send"],
          ["propose_automation", "proposeAutomation"],
        ] as const
      ).map(([scope, label]) => {
        const name = t(`codexUi.${label}`);
        return (
          <Checkbox
            key={scope}
            disabled={locked || scope === "read_meta"}
            checked={scopes.includes(scope)}
            ariaLabel={name}
            onChange={(v) =>
              setScopes((prev) =>
                v
                  ? [
                      ...new Set([
                        ...prev,
                        scope,
                        ...(scope === "read_attachments"
                          ? ["read_body" as const]
                          : []),
                      ]),
                    ]
                  : prev.filter(
                      (k) =>
                        k !== scope &&
                        (scope !== "read_body" || k !== "read_attachments"),
                    ),
              )
            }
          >
            {name}
          </Checkbox>
        );
      })}
    </div>
  );
}
