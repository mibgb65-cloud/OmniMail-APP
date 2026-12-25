import { TodoWorkspace } from "../todo/TodoWorkspace";
import { Activity, useEffect, useState } from "react";
import { ComposeEditor } from "../compose/ComposeEditor";
import { useApp } from "../../state/AppContext";
import type { WorkspaceScreen } from "../../types/ui";
import { CalendarWorkspace } from "../calendar/CalendarWorkspace";
import {
  ContactsWorkspace,
  type useContactsNavState,
} from "../contacts/ContactsWorkspace";
import { MailListPane } from "../mail/MailListPane";
import { ChatWorkspaceView } from "../mail/chat/ChatWorkspaceView";
import { MailReaderPane } from "../mail/reader/MailReaderPane";
import { MuseMailView } from "../muse/MuseMailView";
import { WorkBuddyMailView } from "../workbuddy/WorkBuddyMailView";
import { useOptionalChatView } from "../../state/ChatViewContext";

export type StageRoute =
  "mail" | "contacts" | "muse" | "workbuddy" | "calendar" | "todo";

/** 读不到 CSS 变量时的兜底退场时长，与 tokens.css 的 --dur-route-exit 保持一致 */
const ROUTE_EXIT_FALLBACK_MS = 120;

/** 读取形如 "320ms" 的 CSS 时长变量，返回毫秒；解析失败时用兜底值 */
function readMsVar(name: string, fallback: number): number {
  if (typeof window === "undefined") return fallback;
  const raw = window
    .getComputedStyle(document.documentElement)
    .getPropertyValue(name)
    .trim();
  if (!raw) return fallback;
  const value = Number.parseFloat(raw);
  if (!Number.isFinite(value) || value <= 0) return fallback;
  return raw.endsWith("s") && !raw.endsWith("ms") ? value * 1000 : value;
}

export function resolveStageRoute(screen: WorkspaceScreen): StageRoute {
  if (screen === "contacts") return "contacts";
  if (screen === "muse") return "muse";
  if (screen === "workbuddy") return "workbuddy";
  if (screen === "todo") return "todo";
  if (screen === "calendar") return "calendar";
  return "mail";
}

function renderStageContent(
  route: StageRoute,
  contactsNav: ReturnType<typeof useContactsNavState>,
  chatMode: boolean,
  readOnlyExit = false,
  composing = false,
) {
  if (route === "mail") {
    if (chatMode) {
      return (
        <ChatWorkspaceView readOnlyExit={readOnlyExit} composing={composing} />
      );
    }
    return (
      <>
        <MailListPane readOnlyExit={readOnlyExit} />
        <Activity mode={composing ? "hidden" : "visible"}>
          <MailReaderPane />
        </Activity>
      </>
    );
  }
  return (
    <Activity mode={composing ? "hidden" : "visible"}>
      {renderWorkspace(route, contactsNav, readOnlyExit)}
    </Activity>
  );
}

function renderWorkspace(
  route: Exclude<StageRoute, "mail">,
  contactsNav: ReturnType<typeof useContactsNavState>,
  readOnlyExit: boolean,
) {
  if (route === "contacts") {
    return <ContactsWorkspace nav={contactsNav} readOnlyExit={readOnlyExit} />;
  }
  if (route === "muse") {
    return <MuseMailView readOnlyExit={readOnlyExit} />;
  }
  if (route === "workbuddy") {
    return <WorkBuddyMailView readOnlyExit={readOnlyExit} />;
  }
  if (route === "todo") return <TodoWorkspace readOnly={readOnlyExit} />;
  return <CalendarWorkspace readOnly={readOnlyExit} />;
}

export function WorkspaceStageSlot({
  activeRoute,
  contactsNav,
  aiDocked,
}: {
  activeRoute: StageRoute;
  contactsNav: ReturnType<typeof useContactsNavState>;
  aiDocked?: boolean;
}) {
  const chatView = useOptionalChatView();
  const { workspace, composePaneOpen } = useApp();
  const isChatMode = chatView?.viewMode === "chat";
  const [prevRoute, setPrevRoute] = useState<StageRoute>(activeRoute);
  const [routeDir, setRouteDir] = useState<"fwd" | "back" | undefined>();
  const [exitingRoute, setExitingRoute] = useState<StageRoute | null>(null);

  if (activeRoute !== prevRoute) {
    setRouteDir(activeRoute === "mail" ? "back" : "fwd");
    setExitingRoute(prevRoute);
    setPrevRoute(activeRoute);
  }

  // 退出视图要留到退场动画结束再卸载，否则旧视图会提前消失、露出空白底色。
  // 时长取自 CSS 变量 --dur-route-exit（styles/tokens.css），改样式时无需再同步改这里。
  useEffect(() => {
    if (!exitingRoute) return;
    const timer = window.setTimeout(
      () => setExitingRoute(null),
      readMsVar("--dur-route-exit", ROUTE_EXIT_FALLBACK_MS),
    );
    return () => window.clearTimeout(timer);
  }, [exitingRoute]);

  return (
    <div className="route-slot-wrap workspace-sheet" data-ai-docked={aiDocked}>
      {exitingRoute && (
        <div
          className="route-exit-layer"
          data-sheet={exitingRoute}
          inert
          aria-hidden="true"
        >
          {renderStageContent(exitingRoute, contactsNav, isChatMode, true)}
        </div>
      )}
      <div
        key={activeRoute}
        className="route-main-stage"
        data-dir={routeDir}
        data-sheet={activeRoute}
      >
        {renderStageContent(
          activeRoute,
          contactsNav,
          isChatMode,
          false,
          composePaneOpen,
        )}
        <ComposeEditor
          popup={workspace.settings.composeDisplayMode === "popup"}
        />
      </div>
    </div>
  );
}
