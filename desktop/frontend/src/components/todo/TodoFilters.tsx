import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import type { TodoFilter } from "./todoModel";

interface Props {
  total: number;
  done: number;
  filter: TodoFilter;
  onChange: (filter: TodoFilter) => void;
}

export function TodoFilters({ total, done, filter, onChange }: Props) {
  const { t } = useI18n();
  const filters = [
    ["all", t("calendar.todoAll"), total],
    ["open", t("calendar.todoOpen"), total - done],
    ["done", t("calendar.todoDone"), done],
  ] as const;
  return (
    <div
      className="todo-filters"
      role="group"
      aria-label={t("calendar.todoNav")}
    >
      <div className="segmented">
        {filters.map(([key, label, count]) => (
          <Button
            key={key}
            variant="plain"
            aria-pressed={key === filter}
            onClick={() => onChange(key)}
          >
            {label}
            <span>{count}</span>
          </Button>
        ))}
      </div>
      {total > 0 && (
        <div className="todo-progress">
          <progress
            aria-label={t("calendar.todoProgress", { done, total })}
            max={total}
            value={done}
          />
          {t("calendar.todoProgress", { total, done })}
        </div>
      )}
    </div>
  );
}
