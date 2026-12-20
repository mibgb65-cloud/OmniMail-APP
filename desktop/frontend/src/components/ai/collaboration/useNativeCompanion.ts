import { useEffect, useLayoutEffect, useState } from "react";
import { SyncAgentCompanion } from "../../../../bindings/omnimail/desktopservice";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { onAgentEvent } from "../../../state/agentEventDispatch";
import type { CompanionProps, CompanionView } from "./companionFrame";

type Action = Pick<CompanionView, "profileId" | "sessionId" | "turnId"> & {
  action: string;
  callId: string;
};
let revision = 0;
function sync(view: CompanionView | null) {
  revision = Math.max(
    revision + 1,
    Math.floor((performance.timeOrigin + performance.now()) * 1000),
  );
  return SyncAgentCompanion(revision, view);
}

export function useNativeCompanion(
  view: CompanionView | null,
  act: CompanionProps["act"],
) {
  const [fallback, setFallback] = useState("");
  const native = isWailsDesktop() && (!view || fallback !== view.turnId);
  useLayoutEffect(() => {
    if (!native || !view) return;
    return onAgentEvent<Action>("omnimail:companion:action", (event) => {
      if (
        event.profileId === view.profileId &&
        event.sessionId === view.sessionId &&
        event.turnId === view.turnId
      ) {
        if (event.action === "fallback") setFallback(view.turnId);
        else act(event.action, event.callId);
      }
    });
  }, [native, view, act]);
  // 流式回复每个分片都会触发父级渲染。只在实际显示内容变化时跨窗口同步。
  const payload = native && view ? JSON.stringify(view) : "";
  useEffect(() => {
    if (!native) return;
    const frame: CompanionView | null = payload ? JSON.parse(payload) : null;
    let active = true;
    const recover = () => {
      if (active && frame) setFallback(frame.turnId);
    };
    void sync(frame).then((ok) => {
      if (!ok) recover();
    }, recover);
    return () => {
      active = false;
    };
  }, [native, payload]);
  useEffect(() => {
    if (!native) return;
    return () => {
      void sync(null).catch(() => undefined);
    };
  }, [native]);
  return native;
}
