import type { ReactNode } from "react";

export function SettingDescription({
  heading,
  desc,
  section = false,
}: {
  heading: ReactNode;
  desc?: ReactNode;
  section?: boolean;
}) {
  return (
    <div className="settings-copy">
      {section ? (
        <h3 className="settings-section-title">{heading}</h3>
      ) : (
        <div className="settings-field-title">{heading}</div>
      )}
      {desc && (
        <div className="text-xs text-muted settings-field-description">
          {desc}
        </div>
      )}
    </div>
  );
}
