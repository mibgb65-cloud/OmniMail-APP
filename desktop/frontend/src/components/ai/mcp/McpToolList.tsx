import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { matchingTools, type ToolSection } from "./catalogGroups";

export interface PromptTarget {
  remaining: number;
  onInsert: (text: string) => void;
}

export function McpToolList({
  sections,
  query,
  remaining,
  onInsert,
  loading,
}: PromptTarget & {
  sections: ToolSection[];
  query: string;
  loading: boolean;
}) {
  const { t } = useI18n();
  const [opened, setOpened] = useState("");
  const expandedRow = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    expandedRow.current?.scrollIntoView?.({ block: "nearest" });
  }, [opened]);
  const result = sections
    .map((section) => ({ ...section, tools: matchingTools(section, query) }))
    .filter((section) => section.tools.length);
  if (!result.length)
    return loading ? null : (
      <div role="status" className="agent-mcp-note">
        {t(query ? "agentTools.none" : "agentTools.empty")}
      </div>
    );
  return result.map((section) => (
    <section key={section.id}>
      <div className="agent-mcp-caption">
        {section.status ? section.title : "OmniMail · " + section.title}
      </div>
      {section.tools.map((tool) => {
        const key = section.id + "/" + tool.name;
        const expanded = opened === key;
        const prompt = t("agentTools.useTitle", {
          name: section.source + "/" + tool.name,
        });
        const fits = remaining >= prompt.length;
        return (
          <div
            className="agent-mcp-tool"
            key={key}
            data-open={expanded}
            ref={expanded ? expandedRow : undefined}
          >
            <Button
              variant="plain"
              className="agent-mcp-row"
              aria-expanded={expanded}
              onClick={() => setOpened(expanded ? "" : key)}
            >
              <span>{tool.label}</span>
              {tool.access && <small>{tool.access}</small>}
              <Icon name={expanded ? "chevronUp" : "chevronDown"} size={13} />
            </Button>
            {expanded && (
              <div className="agent-mcp-detail">
                {tool.label !== tool.name && (
                  <code className="selectable">{tool.name}</code>
                )}
                {tool.detail && <span>{tool.detail}</span>}
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={!fits}
                  onClick={() => onInsert(prompt)}
                >
                  <Icon name="plus" size={15} />
                  {t(fits ? "agentTools.toolAction" : "agentTools.limit")}
                </Button>
              </div>
            )}
          </div>
        );
      })}
    </section>
  ));
}
