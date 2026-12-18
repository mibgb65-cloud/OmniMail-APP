import { memo } from "react";
import omniAiLogo from "../../assets/brand/omni-ai.svg";
import { appIcons } from "./iconRegistry";

export type IconName = keyof typeof appIcons | "omniAi";

interface IconProps {
  name: IconName;
  size?: number;
  className?: string;
}

export const Icon = memo(function Icon({
  name,
  size = 16,
  className,
}: IconProps) {
  if (name === "omniAi") {
    return (
      <img
        src={omniAiLogo}
        alt=""
        aria-hidden="true"
        draggable={false}
        width={size}
        height={size}
        className={className}
        style={{ flexShrink: 0 }}
      />
    );
  }
  const Glyph = appIcons[name];
  return (
    <Glyph
      width={size}
      height={size}
      className={className}
      aria-hidden="true"
      focusable="false"
      style={{ flexShrink: 0 }}
    />
  );
});
