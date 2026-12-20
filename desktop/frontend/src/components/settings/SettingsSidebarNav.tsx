import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { SettingsTabId } from "../../types/settings";
import {
  formatVersionTag,
  resolveBuildChannel,
} from "../../utils/updateFormat";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import type { getSettingsNav } from "./settingsNav";

export function SettingsSidebarNav({
  tab,
  query,
  visibleTabs,
  onQueryChange,
  onSelectTab,
}: {
  tab: SettingsTabId;
  query: string;
  visibleTabs: ReturnType<typeof getSettingsNav>;
  onQueryChange: (val: string) => void;
  onSelectTab: (id: SettingsTabId) => void;
}) {
  const { workspace, updateStore, mcpStore } = useApp();
  const { t } = useI18n();
  const hasUpdate = updateStore.chipVisible;
  const mcpRunning = mcpStore.status.running && !mcpStore.status.paused;
  const mcpPaused = mcpStore.status.enabled && mcpStore.status.paused;
  const buildChannel = resolveBuildChannel(
    updateStore.buildInfo.channel,
    updateStore.buildInfo.version,
  );
  const updateTone =
    updateStore.flowState === "ready" || updateStore.flowState === "installing"
      ? "ready"
      : "accent";

  return (
    <nav className="settings-nav" aria-label={t("settings.navAria")}>
      <div className="settings-nav-top">
        <div className="settings-nav-title">{t("settings.navTitle")}</div>
        <Input
          type="search"
          style={{ height: 32 }}
          value={query}
          onChange={(e) => onQueryChange(e.target.value)}
          aria-label={t("settings.searchPlaceholder")}
          placeholder={t("settings.searchPlaceholder")}
        />
      </div>

      <FadeScroll
        className="settings-nav-scroll"
        surface="--bg-surface"
        label={t("settings.navScrollLabel")}
      >
        {visibleTabs.length === 0 && (
          <p className="text-xs text-muted" role="status">
            {t("settings.noResults")}
          </p>
        )}
        {visibleTabs.map((item) => (
          <Button
            variant="plain"
            key={item.id}
            aria-current={tab === item.id ? "page" : undefined}
            className={`nav-item${tab === item.id ? " active" : ""}`}
            onClick={() => onSelectTab(item.id)}
          >
            <span className="nav-item-main">
              <Icon name={item.icon} size={14} />
              <span className="nav-item-label">{item.label}</span>
            </span>
            {item.id === "accounts" && (
              <span className="nav-count">{workspace.accounts.length}</span>
            )}
            {item.id === "mcp" && (mcpRunning || mcpPaused) && (
              <span
                className="mcp-nav-status-pill"
                data-tone={mcpRunning ? "running" : "paused"}
              >
                <span className="mcp-nav-status-dot" aria-hidden="true" />
                <span>
                  {mcpRunning
                    ? t("mcp.navRunningPill")
                    : t("mcp.navPausedPill")}
                </span>
              </span>
            )}
            {item.id === "about" && hasUpdate && (
              <span
                className="settings-nav-update-dot"
                data-tone={updateTone}
              />
            )}
          </Button>
        ))}
      </FadeScroll>

      <Button
        variant="plain"
        className="sidebar-footer-card"
        style={{ width: "100%", textAlign: "left", flexShrink: 0 }}
        onClick={() => onSelectTab("about")}
      >
        <div className="row-between" style={{ width: "100%", gap: 6 }}>
          <span className="settings-footer-title truncate">
            {t("settings.footerAboutTitle")}
          </span>
          {hasUpdate ? (
            <span
              className="settings-footer-update-pill"
              data-tone={updateTone}
            >
              {t("updater.aboutFooterHasUpdate")}
            </span>
          ) : buildChannel === "alpha" || buildChannel === "beta" ? (
            <span
              className="settings-footer-update-pill"
              data-tone={buildChannel}
            >
              {buildChannel === "alpha" ? "Alpha" : "Beta"}
            </span>
          ) : null}
        </div>
        <div className="text-xs text-muted truncate" style={{ width: "100%" }}>
          {t("settings.footerVersion", {
            version: formatVersionTag(updateStore.buildInfo.version),
          })}
        </div>
      </Button>
    </nav>
  );
}
