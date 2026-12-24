import { useState } from "react";
import { useI18n } from "../../../../i18n";
import { Button } from "../../../ui/button";
import { usePermissionCatalog } from "./PermissionCatalog";
import { PermissionList } from "./PermissionList";
import { catalogFor, groupTools, type Audience } from "./permissions";

export function AccessDirectory() {
  const { t } = useI18n();
  const catalog = usePermissionCatalog();
  const [audience, setAudience] = useState<Audience>("sidebar");
  const tools = catalogFor(catalog, audience);
  const modes = [
    ["sidebar", "access.sidebar"],
    ["background", "access.background"],
  ] as const;
  return (
    <section className="settings-card access-directory">
      <div className="access-heading settings-section-head">
        <div className="settings-item-title">
          <h3 className="settings-section-title">{t("access.filterLabel")}</h3>
          {catalog.length > 0 && (
            <span className="access-note" aria-live="polite">
              {t("access.scopeCount", { count: groupTools(tools).length })} ·{" "}
              {t("access.toolCount", { count: tools.length })}
            </span>
          )}
        </div>
        <div
          className="settings-choice"
          role="group"
          aria-label={t("access.internalMode")}
        >
          {modes.map(([id, title]) => (
            <Button
              variant="plain"
              className="settings-choice-item"
              key={id}
              aria-pressed={audience === id}
              onClick={() => setAudience(id)}
            >
              {t(title)}
            </Button>
          ))}
        </div>
      </div>
      <div className="access-policies" aria-live="polite">
        <div>
          <strong>Omni AI</strong>
          <p>
            {t(
              audience === "background"
                ? "access.omniBackground"
                : "access.omniSidebar",
            )}
          </p>
        </div>
        <div>
          <strong>{t("access.cliEngines")}</strong>
          <p>
            {t("access.internalInfo")} {t("access.internalPolicy")}
          </p>
          {audience === "background" && <p>{t("access.backgroundInfo")}</p>}
        </div>
      </div>
      {catalog.length > 0 && (
        <PermissionList
          key={audience}
          tools={tools}
          audience={audience}
          searchable
        />
      )}
    </section>
  );
}
