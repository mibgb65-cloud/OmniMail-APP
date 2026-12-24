import { useState } from "react";
import type { AgentToolInfo } from "../../../../../bindings/omnimail/internal/mcpserver/models";
import { useI18n } from "../../../../i18n";
import { Checkbox } from "../../../common/Checkbox";
import { Input } from "../../../ui/input";
import { endpointLabel, endpointText, scopeTitle } from "./endpointText";
import { EndpointList } from "./EndpointList";
import { groupTools, type Access, type Audience } from "./permissions";

export function PermissionList({
  tools,
  audience,
  access,
  searchable = false,
}: {
  tools: AgentToolInfo[];
  audience: Audience;
  access?: Access;
  searchable?: boolean;
}) {
  const { t } = useI18n();
  const [search, setSearch] = useState("");
  const [detailed, setDetailed] = useState(false);
  const needle = search.trim().toLowerCase();
  const compact = searchable && !detailed;
  const groups = groupTools(tools)
    .map((group) => {
      const title = t(scopeTitle(group.scope, audience, access));
      const matchScope = [title, group.scope].some((value) =>
        value.toLowerCase().includes(needle),
      );
      const matches = matchScope
        ? group.tools
        : group.tools.filter((tool) =>
            [
              audience === "api" ? tool.http : tool.name,
              endpointLabel(tool.name),
              endpointText(tool.name, audience, access),
            ].some((value) => value?.toLowerCase().includes(needle)),
          );
      return { ...group, title, tools: matches };
    })
    .filter((group) => group.tools.length);
  return (
    <div className="access-list">
      {searchable && (
        <div className="access-search-row">
          <div className="access-filter">
            <Input
              type="search"
              value={search}
              placeholder={t("access.search")}
              aria-label={t("access.search")}
              onChange={(event) => setSearch(event.target.value)}
            />
          </div>
          <Checkbox
            checked={detailed}
            onChange={setDetailed}
            ariaLabel={t("access.showDetails")}
          >
            {t("access.showDetails")}
          </Checkbox>
        </div>
      )}
      {groups.length === 0 && (
        <span role="status" className="access-note">
          {t(needle ? "access.empty" : "access.noTools")}
        </span>
      )}
      {groups.map((group) => (
        <section className="access-group" key={group.scope}>
          <div className="access-group-header">
            <strong>{group.title}</strong>
            {(!compact || (needle && group.scope.includes(needle))) && (
              <code className="selectable">{group.scope}</code>
            )}
          </div>
          <EndpointList
            group={group}
            audience={audience}
            access={access}
            compact={compact}
            search={needle}
          />
        </section>
      ))}
    </div>
  );
}
