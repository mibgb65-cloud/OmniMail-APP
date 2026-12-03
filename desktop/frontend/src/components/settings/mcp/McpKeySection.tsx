import type { ReactNode } from "react";
import { Icon, type IconName } from "../../common/Icon";

export function McpKeySection({
  icon,
  title,
  description,
  detail,
  children,
}: {
  icon: IconName;
  title: string;
  description?: string;
  detail?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="settings-card mcp-key-section" aria-label={title}>
      <header className="mcp-key-section-head">
        <span className="mcp-key-section-icon">
          <Icon name={icon} size={16} />
        </span>
        <div className="mcp-key-section-label">
          <h3>{title}</h3>
          {description && <p className="text-xs text-muted">{description}</p>}
        </div>
        {detail}
      </header>
      {children}
    </section>
  );
}
