import { useState } from "react";
import { TaskHistory } from "./automation/TaskHistory";
import { NativeHistory } from "./codex/NativeHistory";
import type { SessionOperation } from "../../state/useSessionActions";
import type { AgentSession } from "../../types/agent";
import { SessionActions } from "./codex/SessionActions";
import { SessionHistoryEdit } from "./SessionHistoryEdit";
import { SessionHistoryPanel } from "./SessionHistoryPanel";
import { SessionHistoryRows } from "./SessionHistoryRows";

export type HistoryView = {
  id: string;
  operation: "rename" | "delete" | "transcript";
};
export type SessionActionState = { id: string; anchor: HTMLButtonElement };
export interface SessionHistoryContentProps {
  close: () => void;
  current?: AgentSession;
  selected?: AgentSession;
  view: HistoryView | null;
  action: SessionActionState | null;
  sessions: AgentSession[];
  activeSessionId: string;
  archived: boolean;
  query: string;
  locked: boolean;
  manageSession?: (
    session: AgentSession,
    operation: SessionOperation,
    title?: string,
  ) => Promise<boolean>;
  onBack: () => void;
  onEdit: (operation: "rename" | "delete") => void;
  onDismissAction: () => void;
  onQueryChange: (value: string) => void;
  onToggleArchived: () => void;
  onChoose: (item: AgentSession) => void;
  onRestore: (item: AgentSession) => void;
  onToggleAction: (item: AgentSession, anchor: HTMLButtonElement) => void;
  onOpenHistory: () => void;
}

export function SessionHistoryPopoverContent({
  close,
  current,
  selected,
  view,
  action,
  sessions,
  activeSessionId,
  archived,
  query,
  locked,
  manageSession,
  onBack,
  onEdit,
  onDismissAction,
  onQueryChange,
  onToggleArchived,
  onChoose,
  onRestore,
  onToggleAction,
  onOpenHistory,
}: SessionHistoryContentProps) {
  const [tasks, setTasks] = useState(false);
  const visible = sessions.filter(
    (item) =>
      (!item.automationId || archived) &&
      Boolean(item.archived) === archived &&
      item.title.toLowerCase().includes(query.trim().toLowerCase()),
  );
  if (view && current) {
    if (view.operation === "transcript")
      return <NativeHistory key={current.id} id={current.id} back={onBack} />;
    return (
      <SessionHistoryEdit
        key={current.id + view.operation}
        item={current}
        operation={view.operation}
        busy={locked}
        manageSession={manageSession!}
        onBack={onBack}
        onDone={onBack}
      />
    );
  }
  return (
    <>
      <SessionHistoryPanel
        archived={archived}
        tasks={tasks}
        onSelectTasks={(showTasks) => {
          setTasks(showTasks);
          onQueryChange("");
          onDismissAction();
        }}
        hasArchive={sessions.some((item) => item.archived)}
        query={query}
        setQuery={onQueryChange}
        onToggleArchive={() => {
          setTasks(false);
          onToggleArchived();
        }}
      >
        {tasks ? (
          <TaskHistory query={query} locked={locked} close={close} />
        ) : (
          <SessionHistoryRows
            sessions={visible}
            activeSessionId={activeSessionId}
            locked={locked}
            onChoose={onChoose}
            onRestore={onRestore}
            onToggleActions={onToggleAction}
            selectedActionId={action?.id ?? ""}
            showActions={!!manageSession}
          />
        )}
      </SessionHistoryPanel>
      {action && selected && manageSession && (
        <SessionActions
          key={selected.id}
          item={selected}
          anchor={action.anchor}
          busy={locked}
          manageSession={manageSession}
          onEdit={onEdit}
          showHistory={onOpenHistory}
          onDismiss={onDismissAction}
        />
      )}
    </>
  );
}
