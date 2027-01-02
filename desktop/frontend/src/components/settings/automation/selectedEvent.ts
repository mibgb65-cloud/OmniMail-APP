import { changeEvent, scopeOf, type Workflow } from "./workflow";
import { newTask, type Task } from "./tasks";
export function selectedEvent(
  w: Workflow,
  task: Task,
  previous: Map<string, Workflow>,
  event: string,
): Partial<Task> {
  if (w.event === event) return {};
  const defaults = newTask();
  previous.set(scopeOf(w), w);
  const workflow = changeEvent(w, event);
  const source = previous.get(scopeOf(workflow));
  if (
    source &&
    scopeOf(workflow) !== scopeOf(w) &&
    (event !== "schedule" || workflow.filterMail)
  ) {
    const restored = changeEvent(source, event);
    workflow.mode = restored.mode;
    workflow.conditions = restored.conditions;
    workflow.exclude = restored.exclude;
    workflow.view = restored.view;
    workflow.skipAutomatic = restored.skipAutomatic;
  }
  return {
    workflow,
    cadence: event === "schedule" ? "daily" : "event",
    localTime: task.localTime || defaults.localTime,
    localDate: task.localDate || defaults.localDate,
  };
}
