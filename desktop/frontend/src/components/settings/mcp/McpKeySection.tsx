import type { ReactNode } from "react";

export function McpKeySection({
  title,
  description,
  detail,
  className,
  children,
}: {
  title: string;
  description?: string;
  detail?: ReactNode;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section
      className={className ? `mcp-key-section ${className}` : "mcp-key-section"}
      aria-label={title}
    >
      <header className="mcp-key-section-head">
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
