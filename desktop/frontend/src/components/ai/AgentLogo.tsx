import omni from "../../assets/brand/omni-ai.svg";
import codex from "../../assets/providers/codex.png";
import codexDark from "../../assets/providers/codex-dark.png";
import claude from "../../assets/providers/claude.png";
import workBuddy from "../../assets/providers/workbuddy.png";
import antigravity from "../../assets/providers/antigravity.png";
import type { AgentEngineId } from "../../types/agent";

const engineIcons: Record<AgentEngineId, string> = {
  omni,
  codex,
  claude,
  codebuddy: workBuddy,
  agy: antigravity,
};

export function AgentLogo({
  engine,
  size = 18,
}: {
  engine: AgentEngineId;
  size?: number;
}) {
  const imageProps = {
    alt: "",
    draggable: false,
    width: size,
    height: size,
    "aria-hidden": true,
  } as const;
  return (
    <span className="agent-logo" data-engine={engine}>
      <img
        {...imageProps}
        src={engineIcons[engine]}
        className={engine === "codex" ? "brand-logo-light" : undefined}
      />
      {engine === "codex" && (
        <img {...imageProps} src={codexDark} className="brand-logo-dark" />
      )}
    </span>
  );
}
