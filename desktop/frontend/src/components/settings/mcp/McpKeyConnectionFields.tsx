import { useI18n } from "../../../i18n";
import type { McpTransport } from "../../../types/mcp";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import { buildMcpPresets, type McpKeyFormState } from "./McpKeyModal";
import { McpKeySection } from "./McpKeySection";

export function McpKeyConnectionFields({
  form,
  editing,
  submitting,
  profileName,
  onPatch,
  onTransport,
}: {
  form: McpKeyFormState;
  editing: boolean;
  submitting: boolean;
  profileName?: string;
  onPatch: (patch: Partial<McpKeyFormState>) => void;
  onTransport: (transport: McpTransport) => void;
}) {
  const { t } = useI18n();
  const presets = buildMcpPresets(t);
  const isMcp = form.transport === "mcp";
  const transportLabel = t(isMcp ? "mcp.transportMcp" : "mcp.transportApi");
  return (
    <McpKeySection
      icon="code"
      title={t("mcp.transportLabel")}
      description={
        profileName
          ? t("mcp.keyBoundProfile", { name: profileName })
          : t("mcp.boundWorkspacePill")
      }
      detail={
        editing ? (
          <span className="mcp-tag is-neutral">{transportLabel}</span>
        ) : (
          <div
            className="mcp-key-transport"
            role="group"
            aria-label={t("mcp.transportLabel")}
          >
            {(["mcp", "api"] as const).map((transport) => (
              <button
                key={transport}
                type="button"
                className={`btn ${form.transport === transport ? "btn-primary" : "btn-secondary"}`}
                aria-pressed={form.transport === transport}
                disabled={submitting}
                onClick={() => onTransport(transport)}
              >
                {transport === "mcp"
                  ? t("mcp.transportMcp")
                  : t("mcp.transportApi")}
              </button>
            ))}
          </div>
        )
      }
    >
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
        <label className="mcp-field">
          <span className="mcp-field-label">{t("mcp.clientNameLabel")}</span>
          <input
            type="text"
            className="input"
            value={form.name}
            maxLength={64}
            disabled={submitting}
            placeholder={t("mcp.clientNamePlaceholder")}
            onChange={(e) => onPatch({ name: e.target.value })}
          />
        </label>
      </div>
      {!isMcp && (
        <p className="mcp-key-note text-xs text-muted">
          <Icon name="shield" size={14} />
          {t("mcp.apiReadOnlyHint")}
        </p>
      )}
    </McpKeySection>
  );
}
