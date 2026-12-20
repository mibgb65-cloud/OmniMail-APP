import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { statusLabel, type ToolSection } from "./catalogGroups";

export function McpSectionList({
  local,
  external,
  mailCount,
  mailStatus,
  choose,
}: {
  local: ToolSection[];
  external: ToolSection[];
  mailCount?: number;
  mailStatus: string;
  choose: (id: string) => void;
}) {
  const { t } = useI18n();
  const row = (section: ToolSection) => (
    <Button
      key={section.id}
      variant="plain"
      className="agent-mcp-row"
      onClick={() => choose(section.id)}
    >
      <Icon name={section.icon} size={17} />
      <span className="agent-mcp-title" title={section.title}>
        <span className="truncate">{section.title}</span>
        {section.status && <small>{statusLabel(section.status)}</small>}
      </span>
      <small>{section.tools.length}</small>
      <Icon name="chevronRight" size={14} />
    </Button>
  );
  return (
    <>
      {mailCount !== undefined && (
        <section>
          <div className="agent-mcp-caption">
            OmniMail ·{" "}
            {t(
              mailCount === 1 ? "agentTools.oneTool" : "agentTools.toolsCount",
              { count: mailCount },
            )}
            <span data-state={mailStatus}>{statusLabel(mailStatus)}</span>
          </div>
          {local.map(row)}
        </section>
      )}
      {!!external.length && (
        <section>
          <div className="agent-mcp-caption">{t("agentTools.servers")}</div>
          {external.map(row)}
        </section>
      )}
    </>
  );
}
