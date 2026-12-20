import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import {
  ActOnAgentCompanion,
  FitAgentCompanion,
  ReadyAgentCompanion,
} from "../../../../bindings/omnimail/desktopservice";
import { normalizeLanguage, setCurrentLanguage, useI18n } from "../../../i18n";
import { engineDisplayLabel } from "../../../state/agentTurnMerge";
import { Button } from "../../ui/button";
import { AgentLogo } from "../AgentLogo";
import { CompanionPanel } from "./CompanionPanel";
import type { CompanionProps, CompanionView } from "./companionFrame";

interface Snapshot {
  revision: number;
  view: CompanionView;
}

function CompanionIcon({ view, act }: CompanionProps) {
  const { t } = useI18n();
  const origin = useRef<{ x: number; y: number } | null>(null);
  const dragged = useRef(false);
  const label = [
    engineDisplayLabel(view.engine),
    view.label,
    t("collab.open"),
  ].join(" · ");
  return (
    <Button
      variant="plain"
      className="companion-icon"
      aria-label={label}
      title={label}
      data-state={view.state}
      onMouseEnter={() => act("enter")}
      onMouseLeave={() => act("leave")}
      onPointerDown={(e) => {
        if (e.button !== 0 || !e.isPrimary) return;
        dragged.current = false;
        origin.current = { x: e.screenX, y: e.screenY };
        e.currentTarget.setPointerCapture(e.pointerId);
      }}
      onPointerMove={(e) => {
        const start = origin.current;
        if (
          !start ||
          !(e.buttons & 1) ||
          Math.hypot(e.screenX - start.x, e.screenY - start.y) < 4
        )
          return;
        dragged.current = true;
        origin.current = null;
        e.currentTarget.releasePointerCapture(e.pointerId);
        act("drag");
      }}
      onLostPointerCapture={() => {
        origin.current = null;
      }}
      onClick={(e) => {
        if (!dragged.current || !e.detail) act("expand");
      }}
      onKeyDown={(e) => {
        if (e.key === "Escape") act("close");
        if (e.key.startsWith("Arrow")) {
          e.preventDefault();
          act(e.key);
        }
      }}
    >
      <AgentLogo engine={view.engine} size={27} />
      <span className="companion-indicator" aria-hidden="true" />
    </Button>
  );
}

export function NativeCompanion() {
  const [snapshot, setSnapshot] = useState<Snapshot>();
  const panel = useRef<HTMLDivElement>(null);
  const expanded = snapshot?.view.expanded;
  const movingFocus = useRef(false);
  useLayoutEffect(() => {
    if (!movingFocus.current) return;
    movingFocus.current = false;
    if (!document.hasFocus()) return;
    panel.current
      ?.querySelector<HTMLButtonElement>(
        expanded ? ".companion-toggle" : ".companion-icon",
      )
      ?.focus({ preventScroll: true });
  }, [expanded]);
  useEffect(() => {
    let last = 0;
    const off = Events.On("omnimail:companion:frame", (event) => {
      const next = event.data as Snapshot;
      if (next.revision <= last) return;
      last = next.revision;
      const { theme, language } = next.view;
      document.documentElement.dataset.theme = theme;
      document.documentElement.style.colorScheme = theme;
      setCurrentLanguage(normalizeLanguage(language));
      setSnapshot(next);
    });
    void ReadyAgentCompanion().catch(() => undefined);
    return off;
  }, []);
  useLayoutEffect(() => {
    const frame = panel.current;
    if (!snapshot || !frame) return;
    let previous = 0;
    const fit = () => {
      const height = Math.ceil(frame.getBoundingClientRect().height);
      if (height === previous) return;
      previous = height;
      void FitAgentCompanion(snapshot.revision, height).catch(() => undefined);
    };
    fit();
    const resize = new ResizeObserver(fit);
    resize.observe(frame);
    return () => resize.disconnect();
  }, [snapshot]);
  if (!snapshot) return null;
  const { view } = snapshot;
  function act(action: string, callId = "") {
    if (action === "expand" || action === "collapse")
      movingFocus.current = true;
    void ActOnAgentCompanion(view.turnId, action, callId).catch(
      () => undefined,
    );
  }
  return (
    <div
      className="companion-desktop"
      data-expanded={view.expanded}
      ref={panel}
      onContextMenu={(e) => e.preventDefault()}
    >
      {view.expanded ? (
        <CompanionPanel key={view.turnId} view={view} act={act} />
      ) : (
        <CompanionIcon view={view} act={act} />
      )}
    </div>
  );
}
