import { Fragment, useLayoutEffect, useRef } from "react";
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
  const items = visibleTabs.filter((item) => item.id !== "about");
  const about = visibleTabs.find((item) => item.id === "about");
  const selected = useRef<HTMLButtonElement>(null);
  useLayoutEffect(() => {
    selected.current?.scrollIntoView?.({ block: "nearest" });
  }, [tab, query]);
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
          className="settings-search"
          value={query}
          onChange={(e) => onQueryChange(e.target.value)}
          aria-label={t("settings.searchPlaceholder")}
          placeholder={t("settings.searchPlaceholder")}
        />
      </div>

      <FadeScroll
        className="settings-nav-scroll"
        surface="--bg-rail"
        label={t("settings.navScrollLabel")}
      >
        {visibleTabs.length === 0 && (
          <p className="text-xs text-muted" role="status">
            {t("settings.noResults")}
          </p>
        )}
        {items.map((item, index) => (
          <Fragment key={item.id}>
            {item.group !== items[index - 1]?.group && (
              <h3 className="settings-nav-group">{item.group}</h3>
            )}
            <Button
              variant="plain"
              ref={tab === item.id ? selected : undefined}
              aria-current={tab === item.id ? "page" : undefined}
              className={`nav-item${tab === item.id ? " active" : ""}`}
              onClick={() => onSelectTab(item.id)}
            >
              <span className="nav-item-main">
                <Icon name={item.icon} size={15} />
                <span className="nav-item-label">{item.label}</span>
              </span>
              {item.id === "accounts" && (
                <span className="nav-count">{workspace.accounts.length}</span>
              )}
              {item.id === "mcp" &&
                tab !== "mcp" &&
                (mcpRunning || mcpPaused) && (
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
            </Button>
          </Fragment>
        ))}
      </FadeScroll>

      {about && (
        <Button
          variant="plain"
          aria-current={tab === "about" ? "page" : undefined}
          className="settings-nav-footer"
          onClick={() => onSelectTab("about")}
        >
          <div className="row-between" style={{ width: "100%", gap: 4 }}>
            <span className="nav-item-main settings-footer-title">
              <Icon name={about.icon} size={15} />
              <span>{about.label}</span>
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
          <div
            className="text-xs text-muted truncate"
            style={{ width: "100%", paddingInlineStart: 23 }}
          >
            {t("settings.footerVersion", {
              version: formatVersionTag(updateStore.buildInfo.version),
            })}
          </div>
        </Button>
      )}
    </nav>
  );
}
