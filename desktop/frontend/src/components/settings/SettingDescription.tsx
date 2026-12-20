import type { ReactNode } from "react";

export function SettingDescription({
  heading,
  desc,
}: {
  heading: ReactNode;
  desc?: ReactNode;
}) {
  return (
    <div className="settings-copy">
      <div className="settings-field-title">{heading}</div>
      {desc && (
        <div className="text-xs text-muted settings-field-description">
          {desc}
        </div>
      )}
    </div>
  );
}
