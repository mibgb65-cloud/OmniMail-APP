import { CompanionControls } from "./CompanionControls";
import { useRef } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { engineDisplayLabel } from "../../../state/agentTurnMerge";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { AgentLogo } from "../AgentLogo";
import { useWindowPosition } from "./useWindowPosition";
import { ActivityPreview } from "./ActivityPreview";
import type { CompanionProps } from "./companionFrame";

type PanelProps = CompanionProps & {
  inline?: ReturnType<typeof useWindowPosition>;
  title?: string;
};
export function InlineCompanion(props: PanelProps) {
  const { toastStore } = useApp();
  const inline = useWindowPosition(!!toastStore?.toasts?.length);
  return <CompanionPanel {...props} inline={inline} />;
}

export function CompanionPanel({ view, act, inline, title }: PanelProps) {
  const { t } = useI18n();
  const toggle = useRef<HTMLButtonElement>(null);
  const { engine, expanded, label, state } = view;
  const running = state === "running" || state === "waiting";
  const toggleLabel = t(expanded ? "collab.collapse" : "collab.open");
  return (
    <aside
      ref={inline?.ref}
      style={inline?.position}
      className="agent-companion"
      data-expanded={expanded}
      data-state={state}
      aria-label={t("collab.activity")}
      onMouseEnter={() => act("enter")}
      onMouseLeave={() => act("leave")}
      onKeyDown={(e) => {
        if (e.key === "Escape") {
          e.preventDefault();
          e.stopPropagation();
          act(expanded ? "collapse" : "close");
          if (inline) toggle.current?.focus();
        }
      }}
    >
      <div className="companion-head">
        <Button
          variant="plain"
          className="companion-grip"
          aria-label={t("collab.move")}
          title={t("collab.move")}
          onKeyDown={(e) => {
            if (e.key.startsWith("Arrow")) {
              e.preventDefault();
              act(e.key);
            }
          }}
          {...inline?.handle}
        >
          <AgentLogo engine={engine} size={20} />
        </Button>
        <CompanionControls
          engineName={engineDisplayLabel(engine)}
          label={label}
          title={title}
          expanded={expanded}
          canStop={view.canStop}
          stopping={view.stopping}
          toggle={toggle}
          toggleLabel={toggleLabel}
          stopLabel={t("collab.stop")}
          closeLabel={t("collab.close")}
          act={act}
        />
      </div>
      {expanded && (
        <>
          <ActivityPreview view={view} act={act} />
          <div className="companion-actions">
            {view.canLocate && (
              <Button
                variant="plain"
                onClick={() => act("locate", view.currentId)}
              >
                <Icon name="mail" size={15} />
                {t("collab.locate")}
              </Button>
            )}
            <Button variant="plain" onClick={() => act("chat")}>
              {t(running ? "collab.showChat" : "collab.result")}
              <Icon name="arrowRight" size={14} />
            </Button>
          </div>
        </>
      )}
    </aside>
  );
}
