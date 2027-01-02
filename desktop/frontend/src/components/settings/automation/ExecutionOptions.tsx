import { useEffect, useState } from "react";
import {
  AutomationModels,
  AutomationProviders,
} from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { getSelectedEngineModel } from "../../../state/agentTurnMerge";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { AgentEngineId, AgentModelOption } from "../../../types/agent";
import { AgentModelPicker } from "../../ai/AgentModelPicker";
import { CustomSelect } from "../../common/CustomSelect";
import type { Task } from "./tasks";

export function ExecutionOptions({
  task,
  patch,
}: {
  task: Task;
  patch: (next: Partial<Task>) => void;
}) {
  const { workspace, agentStore } = useApp();
  const { t } = useI18n();
  const profile = workspace.activeProfileId;
  const engine = (task.engine || "codex") as AgentEngineId;
  const omni = engine === "omni";
  const status = agentStore?.engines?.find((item) => item.id === engine);
  const o = task.options ?? {};
  const provider = o.provider || workspace.settings?.aiProvider || "";
  const [providers, setProviders] = useState<string[]>([]);
  const [catalog, setCatalog] = useState<{
    provider: string;
    models: AgentModelOption[];
    error?: boolean;
  }>();
  useEffect(() => {
    if (!omni || !isWailsDesktop() || !provider) return;
    let active = true;
    void AutomationProviders(profile)
      .then((list) => {
        if (active) setProviders(list ?? []);
      })
      .catch(() => {});
    void AutomationModels(profile, provider)
      .then((list) => {
        if (active) setCatalog({ provider, models: list ?? [] });
      })
      .catch(() => {
        if (active) setCatalog({ provider, models: [], error: true });
      });
    return () => {
      active = false;
    };
  }, [profile, provider, omni]);
  const current = catalog?.provider === provider ? catalog : undefined;
  const alternate = omni && provider !== workspace.settings?.aiProvider;
  const models = current?.models.length
    ? current.models
    : alternate
      ? []
      : (status?.models ?? []);
  const defaultModel =
    !alternate && workspace.settings
      ? getSelectedEngineModel(workspace.settings, engine) ||
        status?.defaultModel
      : "";
  const efforts =
    models.find((item) => item.id === (o.model || defaultModel))?.efforts ?? [];
  const update = (fields: NonNullable<Task["options"]>) =>
    patch({ options: { ...o, ...fields } });
  const access = o.access || "";
  return (
    <>
      {omni && provider && (
        <div className="settings-row">
          <span className="settings-field-title">
            {t("automation.provider")}
          </span>
          <CustomSelect
            ariaLabel={t("automation.provider")}
            value={provider}
            options={[...new Set([provider, ...providers])].map((value) => ({
              value,
              label: value,
            }))}
            onChange={(value) =>
              update({ provider: value, model: "", effort: "" })
            }
          />
        </div>
      )}
      <div className="settings-row">
        <span className="settings-field-title">{t("automation.model")}</span>
        <AgentModelPicker
          value={o.model ?? ""}
          defaultModel={defaultModel}
          models={models}
          ariaLabel={t("automation.model")}
          onChange={(model) => update({ model, effort: "" })}
        />
      </div>
      {current?.error && (
        <span className="text-xs text-muted">
          {t("automation.manualModel")}
        </span>
      )}
      {(!!efforts.length || o.effort) && (
        <div className="settings-row">
          <span className="settings-field-title">{t("omni.effort")}</span>
          <CustomSelect
            value={o.effort || ""}
            ariaLabel={t("omni.effort")}
            options={[
              "",
              ...new Set([...efforts, ...(o.effort ? [o.effort] : [])]),
            ].map((value) => ({
              value,
              label: value || t("agentCopilot.modelFollowDefault"),
            }))}
            onChange={(effort) => update({ effort })}
          />
        </div>
      )}
      <div className="settings-row">
        <span className="settings-field-title">{t("automation.access")}</span>
        <CustomSelect
          value={access}
          ariaLabel={t("automation.access")}
          options={[
            { value: "", label: t("automation.legacyAccess") },
            { value: "read", label: t("automation.autoRead") },
            { value: "write", label: t("automation.autoWrite") },
          ]}
          onChange={(value) => update({ access: value })}
        />
      </div>
      <span className="text-xs text-muted">
        {t(
          access === "write"
            ? "automation.writeScope"
            : access === "read"
              ? "automation.readScope"
              : omni
                ? "automation.readInLegacy"
                : "automation.cliLegacy",
        )}
      </span>
    </>
  );
}
