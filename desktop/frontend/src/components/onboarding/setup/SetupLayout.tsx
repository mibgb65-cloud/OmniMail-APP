import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import "./setup.css";
import "./setup-motion.css";
import "./setup-slide.css";

export {
  OnboardingTopBar,
  SetupStage,
  SetupStepLayer,
} from "./SetupStageContext";
export { SetupIntro, SetupPanel, type SetupPanelProps } from "./SetupStepPanes";

export type Step = 1 | 2 | 3 | 4;

const STEP_ITEMS = [
  { step: 1 as Step, key: "onboarding.welcome" },
  { step: 2 as Step, key: "onboarding.mailStep" },
  { step: 3 as Step, key: "onboarding.importStep" },
  { step: 4 as Step, key: "onboarding.aiStep" },
] as const;

interface ThumbRect {
  left: number;
  width: number;
  ready: boolean;
}

export function SetupProgress({
  step,
  maxReached = step,
  disabled = false,
  onSelectStep,
}: {
  step: Step;
  maxReached?: Step;
  disabled?: boolean;
  onSelectStep?: (target: Step) => void;
}) {
  const { t, lang } = useI18n();
  const listRef = useRef<HTMLOListElement>(null);
  const itemRefs = useRef<(HTMLLIElement | null)[]>([]);
  const [thumb, setThumb] = useState<ThumbRect>({
    left: 0,
    width: 0,
    ready: false,
  });
  const [animated, setAnimated] = useState(false);

  const measureThumb = useCallback(() => {
    const activeItem = itemRefs.current[step - 1];
    if (!activeItem) return;
    const left = activeItem.offsetLeft;
    const width = activeItem.offsetWidth;
    setThumb((prev) =>
      prev.ready && prev.left === left && prev.width === width
        ? prev
        : { left, width, ready: true },
    );
  }, [step]);

  useLayoutEffect(() => {
    measureThumb();
  }, [measureThumb, lang]);

  useEffect(() => {
    if (!thumb.ready || animated) return;
    const frame = window.requestAnimationFrame(() => setAnimated(true));
    return () => window.cancelAnimationFrame(frame);
  }, [animated, thumb.ready]);

  useEffect(() => {
    const listEl = listRef.current;
    if (!listEl || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(measureThumb);
    observer.observe(listEl);
    for (const item of itemRefs.current) {
      if (item) observer.observe(item);
    }
    return () => observer.disconnect();
  }, [measureThumb]);

  return (
    <nav
      className="ob-progress"
      aria-label={t("onboarding.pageScrollLabel")}
      data-step={step}
    >
      <ol ref={listRef} className="ob-progress-list" aria-live="polite">
        {STEP_ITEMS.map(({ step: itemStep, key }, index) => {
          const active = step === itemStep;
          const reached = itemStep <= Math.max(step, maxReached);
          const clickable =
            Boolean(onSelectStep) && reached && !active && !disabled;
          const label = t(key);
          return (
            <li
              key={key}
              ref={(el) => {
                itemRefs.current[index] = el;
              }}
              aria-current={active ? "step" : undefined}
              className={
                active
                  ? "is-reached is-active"
                  : reached
                    ? "is-reached"
                    : undefined
              }
            >
              <Button
                variant="plain"
                className="ob-progress-btn"
                disabled={!clickable}
                data-clickable={clickable ? "true" : undefined}
                onClick={() => onSelectStep?.(itemStep)}
              >
                <span className="ob-progress-dot" aria-hidden="true" />
                <span className="ob-progress-label" data-label={label}>
                  {label}
                </span>
              </Button>
            </li>
          );
        })}
      </ol>
      <div className="ob-progress-track" aria-hidden="true">
        <span
          className="ob-progress-thumb"
          data-ready={thumb.ready ? "true" : "false"}
          data-animated={animated ? "true" : "false"}
          style={{
            transform: `translate3d(${thumb.left}px, 0, 0)`,
            width: `${thumb.width}px`,
          }}
        />
      </div>
    </nav>
  );
}

export function Features() {
  const { t } = useI18n();
  return (
    <ul className="ob-features">
      {(
        [
          ["inbox", "onboarding.featureInbox", "onboarding.inboxDetail"],
          [
            "calendar",
            "onboarding.featureCalendar",
            "onboarding.calendarDetail",
          ],
          ["sparkle", "onboarding.featureAi", "onboarding.aiDetail"],
        ] as const
      ).map(([icon, title, detail]) => (
        <li key={icon}>
          <Icon name={icon} size={21} />
          <div>
            <strong>{t(title)}</strong>
            <p>{t(detail)}</p>
          </div>
        </li>
      ))}
    </ul>
  );
}
