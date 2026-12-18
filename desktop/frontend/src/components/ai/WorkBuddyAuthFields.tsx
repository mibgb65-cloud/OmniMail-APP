import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useState } from "react";
import { useI18n } from "../../i18n";
import type { CodebuddyAuthMode } from "../../types/settings";
import { CustomSelect, type CustomSelectOption } from "../common/CustomSelect";

export function WorkBuddyAuthFields({
  authMode,
  endpoint,
  disabled = false,
  compact = false,
  onChange,
  onDraftChange,
}: {
  authMode: CodebuddyAuthMode;
  endpoint: string;
  disabled?: boolean;
  compact?: boolean;
  onChange: (mode: CodebuddyAuthMode, endpoint?: string) => void;
  onDraftChange?: (draft: string) => void;
}) {
  const { t } = useI18n();
  const [draftUrl, setDraftUrl] = useState(endpoint);
  const [prevEndpoint, setPrevEndpoint] = useState(endpoint);
  if (prevEndpoint !== endpoint) {
    setPrevEndpoint(endpoint);
    setDraftUrl(endpoint);
  }

  const options: CustomSelectOption[] = [
    { value: "internal", label: t("agentCopilot.wbAuthInternal") },
    { value: "selfhosted", label: t("agentCopilot.wbAuthSelfhosted") },
    { value: "ioa", label: t("agentCopilot.wbAuthIoa") },
    { value: "external", label: t("agentCopilot.wbAuthExternal") },
  ];

  const commitEndpoint = () => {
    const trimmed = draftUrl.trim();
    if (trimmed !== endpoint.trim()) {
      onChange("selfhosted", trimmed);
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
      <div
        className="row"
        style={{ gap: 8, flexWrap: "wrap", alignItems: "center" }}
      >
        <span className="text-xs text-muted" style={{ flexShrink: 0 }}>
          {t("agentCopilot.wbAuthModeLabel")}
        </span>
        <div style={{ flex: 1, minWidth: compact ? 200 : 180 }}>
          <CustomSelect
            value={authMode}
            options={options}
            compact={true}
            fullWidth={true}
            minMenuWidth={240}
            disabled={disabled}
            ariaLabel={t("agentCopilot.wbAuthModeAria")}
            onChange={(val) => onChange(val as CodebuddyAuthMode)}
          />
        </div>
      </div>

      {authMode === "selfhosted" && (
        <div className="row" style={{ gap: 6 }}>
          <Input
            type="url"

            style={{ flex: 1, minWidth: 0, height: 30, fontSize: 12 }}
            value={draftUrl}
            disabled={disabled}
            placeholder={t("agentCopilot.wbEndpointPlaceholder")}
            aria-label={t("agentCopilot.wbEndpointPlaceholder")}
            onChange={(e) => {
              setDraftUrl(e.target.value);
              onDraftChange?.(e.target.value);
            }}
            onBlur={commitEndpoint}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                commitEndpoint();
              }
            }}
          />
          {draftUrl.trim() !== endpoint.trim() && (
            <Button
              variant="secondary"
              size="sm"
              disabled={disabled}
              onClick={commitEndpoint}
            >
              {t("agentCopilot.wbEndpointSaveBtn")}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
