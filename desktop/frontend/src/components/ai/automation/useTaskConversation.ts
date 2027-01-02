import { createContext, useContext } from "react";
import type { Run } from "../../settings/automation/tasks";
import type { useAutomations } from "../../settings/automation/useAutomations";

type Conversation = ReturnType<typeof useAutomations> & { sessionRun?: Run };
export const Tasks = createContext<Conversation | null>(null);

export function useTaskConversation() {
  return useContext(Tasks);
}

export function useTaskModel() {
  const record = useTaskConversation()?.sessionRun;
  if (record?.engine !== "omni" || !record.model) return "";
  return [record.provider, record.model, record.effort]
    .filter(Boolean)
    .join(" · ");
}
