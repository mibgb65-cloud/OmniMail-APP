import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useI18n } from "../../../i18n";
import type { McpTransport } from "../../../types/mcp";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import { buildMcpPresets, type McpKeyFormState } from "./McpKeyModal";
import "./mcpKeyConnectionFields.css";

export function McpTransportSegmented({
  transport,
  editing,
  submitting,
  onChange,
}: {
  transport: McpTransport;
  editing: boolean;
  submitting: boolean;
  onChange: (next: McpTransport) => void;
}) {
  const { t } = useI18n();
  const label = t(
    transport === "mcp" ? "mcp.transportMcp" : "mcp.transportApi",
  );

  if (editing) {
    return <span className="mcp-tag is-neutral">{label}</span>;
  }

  return (
    <div
      className="mcp-transport-seg"
      role="group"
      aria-label={t("mcp.transportLabel")}
    >
      {(["mcp", "api"] as const).map((item) => {
        const active = transport === item;
        return (
          <Button
            variant="plain"
            key={item}
            className={`mcp-transport-seg-btn${active ? " is-active" : ""}`}
            aria-pressed={active}
            disabled={submitting}
            onClick={() => onChange(item)}
          >
            {item === "mcp" ? t("mcp.transportMcp") : t("mcp.transportApi")}
          </Button>
        );
      })}
    </div>
  );
}

export function McpKeyConnectionFields({
  form,
  editing,
  submitting,
  onPatch,
}: {
  form: McpKeyFormState;
  editing: boolean;
  submitting: boolean;
  onPatch: (patch: Partial<McpKeyFormState>) => void;
}) {
  const { t } = useI18n();
  const presets = buildMcpPresets(t);
  const isMcp = form.transport === "mcp";

  return (
    <div className="mcp-key-identity-group">
      <div className={`mcp-key-identity${isMcp ? " has-preset" : ""}`}>
        {isMcp && (
          <div className="mcp-field">
            <span className="mcp-field-label">{t("mcp.presetLabel")}</span>
            <CustomSelect
              value={form.preset}
              fullWidth
              ariaLabel={t("mcp.presetLabel")}
              disabled={submitting}
              options={presets.map(([value, label]) => ({ value, label }))}
              onChange={(value) => {
                const selected = presets.find(([id]) => id === value);
                if (!selected) return;
                const [preset, , defaultName] = selected;
                const cur = form.name.trim();
                const keep =
                  editing &&
                  !presets.some(
                    ([, label, name]) => label === cur || name === cur,
                  );
                onPatch({ preset, name: keep ? form.name : defaultName });
              }}
            />
          </div>
        )}
        <Label className="mcp-field">
          <span className="mcp-field-label">{t("mcp.clientNameLabel")}</span>
          <Input
            type="text"

            value={form.name}
            maxLength={64}
            disabled={submitting}
            placeholder={t("mcp.clientNamePlaceholder")}
            onChange={(e) => onPatch({ name: e.target.value })}
          />
        </Label>
      </div>
      {!isMcp && (
        <p className="mcp-perm-callout is-info text-xs">
          <Icon name="info" size={14} />
          <span>{t("mcp.apiReadOnlyHint")}</span>
        </p>
      )}
    </div>
  );
}
