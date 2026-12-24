import { useI18n } from "../../../../i18n";
import { endpointLabel, endpointText } from "./endpointText";
import { scopeLabels } from "../mcpPermissions";
import {
  isScope,
  type Access,
  type Audience,
  type PermissionGroup,
} from "./permissions";

function Dependency({ scope, access }: { scope: string; access?: Access }) {
  const { t } = useI18n();
  if (!isScope(scope)) return null;
  const missing = access && !access.scopes.includes(scope);
  return (
    <span
      className={missing ? "access-condition is-missing" : "access-condition"}
    >
      {t(missing ? "access.missing" : "access.requires", {
        name: t(scopeLabels[scope]),
      })}
    </span>
  );
}

export function EndpointList({
  group,
  audience,
  access,
  compact = false,
  search,
}: {
  group: PermissionGroup & { title?: string };
  audience: Audience;
  access?: Access;
  compact?: boolean;
  search?: string;
}) {
  const { t } = useI18n();
  const external = audience === "mcp";
  const dependency = group.tools[0]?.extraScope;
  const sharedDependency =
    external &&
    dependency &&
    group.tools.every((tool) => tool.extraScope === dependency);
  return (
    <div className="access-endpoints">
      {external && group.tools.some((tool) => tool.allAccounts) && (
        <span className="access-note">{t("access.needAll")}</span>
      )}
      {sharedDependency && <Dependency scope={dependency} access={access} />}
      {group.tools.map((tool) => {
        const label = endpointLabel(tool.name);
        const detail = endpointText(tool.name, audience, access);
        // 搜索命中详细用途时，直接显示命中的说明。
        const showDetail =
          !compact ||
          !label ||
          (search && detail.toLowerCase().includes(search));
        const description = showDetail ? detail : label;
        const code = audience === "api" ? tool.http : tool.name;
        return (
          <div className="access-endpoint" key={tool.name}>
            <code className="selectable">{code}</code>
            <div>
              {description !== code &&
                description !== group.title &&
                description}
              {tool.internalOnly && (
                <span className="access-condition">
                  {t("access.internalOnly")}
                </span>
              )}
              {external && tool.extraScope && !sharedDependency && (
                <Dependency scope={tool.extraScope} access={access} />
              )}
            </div>
          </div>
        );
      })}
      {group.scope === "send_mail" && (
        <span className="access-note">
          {t("access.sendHint")} {external && t("access.draftHint")}
        </span>
      )}
    </div>
  );
}
