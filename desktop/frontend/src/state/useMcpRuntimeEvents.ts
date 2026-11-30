import { Events } from "@wailsio/runtime";
import { useEffect, useRef } from "react";
import { isWailsDesktop } from "./storageHelpers";

export function useMcpRuntimeEvents(handlers: {
  onRefresh: () => void;
  onProfileSwitched: () => void;
  onOpenDraft: (draftId: string) => void;
}) {
  const ref = useRef(handlers);
  useEffect(() => {
    ref.current = handlers;
  }, [handlers]);

  useEffect(() => {
    if (!isWailsDesktop()) return;
    const offs = [
      Events.On("omnimail:mcp:status-changed", () => ref.current.onRefresh()),
      Events.On("omnimail:mcp:approval-updated", () => ref.current.onRefresh()),
      Events.On("omnimail:mcp:audit-appended", () => ref.current.onRefresh()),
      Events.On("omnimail:profile:switched", () =>
        ref.current.onProfileSwitched(),
      ),
      Events.On("omnimail:mcp:open-draft", (ev) => {
        const d = ev.data as { draftId?: string } | undefined;
        if (d?.draftId) ref.current.onOpenDraft(d.draftId);
      }),
    ];
    return () => offs.forEach((off) => off());
  }, []);
}
