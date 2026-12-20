import { useLayoutEffect, useRef, useState, type KeyboardEvent } from "react";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { mailSections, serverSections } from "./catalogGroups";
import { McpSectionList } from "./McpSectionList";
import { McpToolList, type PromptTarget } from "./McpToolList";
import { useMcpCatalog } from "./useMcpCatalog";

export function McpBrowser({
  onSettings,
  ...target
}: PromptTarget & { onSettings: () => void }) {
  const { t } = useI18n();
  const {
    mail,
    mailStatus,
    servers,
    codex,
    waiting,
    onRetryMail,
    onRetryServers,
  } = useMcpCatalog();
  const [selected, setSelected] = useState("");
  const [query, setQuery] = useState("");
  const search = useRef<HTMLInputElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const local = mailSections(mail ?? []);
  const external = serverSections(waiting ? [] : (servers ?? []));
  const sections = [...local, ...external];
  const current = sections.find((section) => section.id === selected);
  const filtering = !!query.trim();
  const choose = (id: string) => {
    setSelected(id);
    setQuery("");
  };

  useLayoutEffect(() => {
    search.current?.focus({ preventScroll: true });
  }, [selected]);
  useLayoutEffect(() => {
    if (list.current) list.current.scrollTop = 0;
  }, [query, selected]);
  function navigate(event: KeyboardEvent) {
    if (event.nativeEvent.isComposing || !list.current) return;
    const items = Array.from(
      list.current.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"),
    );
    const index = items.indexOf(document.activeElement as HTMLButtonElement);
    if (event.key === "Enter" && event.target === search.current) {
      event.preventDefault();
      items[0]?.click();
      return;
    }
    if (event.key !== "ArrowUp" && event.key !== "ArrowDown") return;
    event.preventDefault();
    const next = index + (event.key === "ArrowUp" ? -1 : 1);
    (
      items[index === -1 && next < 0 ? items.length - 1 : next] ??
      search.current
    )?.focus();
  }
  const failed = (message: string, onRetry: () => void) => (
    <div className="agent-mcp-note" role="alert">
      <span>{message}</span>
      <Button variant="ghost" size="sm" onClick={onRetry}>
        {t("agentTools.retryTools")}
      </Button>
    </div>
  );
  const loading =
    mail === undefined || (codex && !waiting && servers === undefined);
  return (
    <>
      <div className="agent-mcp-head">
        {current && (
          <Button
            variant="iconCompact"
            aria-label={t("agentTools.back")}
            onClick={() => choose("")}
          >
            <Icon name="arrowLeft" size={17} />
          </Button>
        )}
        <strong className="truncate">
          {current?.title ?? t("agentTools.toolTitle")}
        </strong>
        <Button
          variant="iconCompact"
          aria-label={t("agentTools.settings")}
          title={t("agentTools.settings")}
          onClick={onSettings}
        >
          <Icon name="settings" size={16} />
        </Button>
      </div>
      <Label className="agent-model-search-row">
        <Icon name="search" size={16} />
        <Input
          ref={search}
          variant="plain"
          type="search"
          className="agent-model-search"
          autoComplete="off"
          spellCheck={false}
          placeholder={t("agentTools.search")}
          aria-label={t("agentTools.search")}
          value={query}
          onKeyDown={navigate}
          onChange={(e) => setQuery(e.target.value)}
        />
      </Label>
      <FadeScroll
        className="agent-mcp-scroll"
        surface="--bg-popover"
        viewportProps={{ ref: list, tabIndex: -1, onKeyDown: navigate }}
      >
        {current || filtering ? (
          <McpToolList
            key={selected + query}
            sections={current ? [current] : sections}
            query={query}
            loading={(loading || (codex && waiting)) && !current}
            {...target}
          />
        ) : (
          <McpSectionList
            local={local}
            external={external}
            mailCount={mail?.length}
            mailStatus={mailStatus}
            choose={choose}
          />
        )}
        {!current && (
          <>
            {mail === null && failed(t("agentTools.failedTools"), onRetryMail)}
            {codex &&
              !waiting &&
              servers === null &&
              failed(t("agentTools.serverFailed"), onRetryServers)}
            {codex && waiting && (
              <div className="agent-mcp-note" role="status">
                {t("agentTools.serverPending")}
              </div>
            )}
            {loading && (
              <div className="agent-mcp-note" role="status">
                <i className="agent-connect-spinner" aria-hidden="true" />
                {t("agentTools.loadTools")}
              </div>
            )}
          </>
        )}
      </FadeScroll>
    </>
  );
}
