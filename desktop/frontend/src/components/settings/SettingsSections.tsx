import {
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useI18n, type TranslationKey } from "../../i18n";
import { Button } from "../ui/button";
import "./settings-sections.css";

export function SettingsSections<Id extends string>({
  label,
  tabs,
  active,
  onSelect,
  pages,
}: {
  label: string;
  tabs: readonly { id: Id; title: TranslationKey }[];
  active: Id;
  onSelect: (id: Id) => void;
  pages: Record<Id, ReactNode>;
}) {
  const { t } = useI18n();
  const prefix = useId();
  const nav = useRef<HTMLDivElement>(null);
  // 按需挂载各分区，切换时保留未保存的输入和正在进行的连接测试。
  const [visited, setVisited] = useState(() => new Set([active]));
  if (!visited.has(active)) setVisited(new Set(visited).add(active));
  useLayoutEffect(() => {
    const viewport = nav.current?.closest(".fade-scroll-viewport");
    if (viewport) viewport.scrollTop = 0;
  }, [active]);
  return (
    <div className="settings-sections">
      <div
        className="settings-section-tabs"
        ref={nav}
        role="tablist"
        aria-label={label}
      >
        {tabs.map(({ id, title }, index) => (
          <Button
            key={id}
            variant="plain"
            role="tab"
            id={prefix + id}
            aria-controls={prefix + id + "-panel"}
            aria-selected={active === id}
            tabIndex={active === id ? 0 : -1}
            onClick={() => onSelect(id)}
            onKeyDown={(event) => {
              const next = {
                ArrowRight: (index + 1) % tabs.length,
                ArrowLeft: (index + tabs.length - 1) % tabs.length,
                Home: 0,
                End: tabs.length - 1,
              }[event.key];
              if (next === undefined) return;
              event.preventDefault();
              onSelect(tabs[next].id);
              const buttons =
                nav.current?.querySelectorAll<HTMLButtonElement>(
                  '[role="tab"]',
                );
              buttons?.[next]?.focus({ preventScroll: true });
            }}
          >
            {t(title)}
          </Button>
        ))}
      </div>
      {tabs.map(({ id }) => (
        <div
          role="tabpanel"
          id={prefix + id + "-panel"}
          key={id}
          aria-labelledby={prefix + id}
          hidden={active !== id}
          className="settings-stack"
        >
          {visited.has(id) && pages[id]}
        </div>
      ))}
    </div>
  );
}
