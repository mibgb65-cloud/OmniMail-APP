import { TaskRow } from "./TaskRow";
import { type Run, type Task } from "./tasks";
import { TaskTemplates } from "./TaskTemplates";

import type { useAutomations } from "./useAutomations";

type Controls = ReturnType<typeof useAutomations>;

export function TaskList({
  tasks,
  runs,
  controls,
}: {
  tasks: Task[];
  runs: Run[];
  controls: Controls;
}) {
  const latest = new Map<string, Run>();
  for (const run of runs)
    if (!latest.has(run.taskId)) latest.set(run.taskId, run);
  if (!tasks.length)
    return <TaskTemplates busy={controls.busy} edit={controls.edit} />;
  return (
    <>
      {tasks.map((task) => (
        <TaskRow
          key={task.id}
          task={task}
          run={latest.get(task.id)}
          controls={controls}
        />
      ))}
    </>
  );
}
