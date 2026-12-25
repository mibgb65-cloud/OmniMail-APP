import {
  useCallback,
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
  type ComponentPropsWithRef,
  type CSSProperties,
  type ReactNode,
} from "react";
import { useI18n } from "../../../../i18n";
import { useApp } from "../../../../state/AppContext";
import { Icon } from "../../../common/Icon";
import { Tooltip } from "../../../common/Tooltip";
import { Button } from "../../../ui/button";
import { Input } from "../../../ui/input";
import { captureReadingPosition } from "./readingPosition";

const MIN = 50;
const MAX = 200;
const STEP = 10;
const DEFAULT = 100;

type ReaderProps = Pick<
  ComponentPropsWithRef<"div">,
  "children" | "className" | "ref"
> & {
  footerStart?: ReactNode;
  footerEndRef?: ComponentPropsWithRef<"div">["ref"];
};

function isZoom(value: number) {
  return value >= MIN && value <= MAX && value % STEP === 0;
}

function readZoom(key: string) {
  try {
    const value = Number(localStorage.getItem(key));
    if (isZoom(value)) return value;
  } catch {
    // 本地存储不可用时仍可在当前阅读区调整。
  }
  return DEFAULT;
}

export function ZoomableReader(props: ReaderProps) {
  const { workspace } = useApp();
  const storageKey = "omnimail.reader.zoom.v1." + workspace.activeProfileId;
  return <ReaderArea key={storageKey} storageKey={storageKey} {...props} />;
}

function ReaderArea({
  storageKey,
  ref,
  className,
  children,
  footerStart,
  footerEndRef,
}: ReaderProps & { storageKey: string }) {
  const { t } = useI18n();
  const [zoom, setZoom] = useState(() => readZoom(storageKey));
  const area = useRef<HTMLDivElement>(null);
  const restore = useRef<(() => void) | undefined>(undefined);
  useImperativeHandle(ref, () => area.current!, []);

  const changeZoom = useCallback(
    (next: number) => {
      if (!isZoom(next) || next === zoom) return;
      restore.current = captureReadingPosition(area.current);
      setZoom(next);
      try {
        localStorage.setItem(storageKey, String(next));
      } catch {
        // 当前阅读区继续使用内存中的比例。
      }
    },
    [storageKey, zoom],
  );

  useLayoutEffect(() => {
    restore.current?.();
    restore.current = undefined;
  }, [zoom]);

  useEffect(() => {
    const node = area.current!;
    const onWheel = (event: WheelEvent) => {
      if (
        !(event.ctrlKey || event.metaKey) ||
        !event.deltaY ||
        !(event.target instanceof Element) ||
        !event.target.closest(".thread-body")
      )
        return;
      event.preventDefault();
      changeZoom(zoom - Math.sign(event.deltaY) * STEP);
    };
    node.addEventListener("wheel", onWheel, { passive: false });
    return () => node.removeEventListener("wheel", onWheel);
  }, [zoom, changeZoom]);

  return (
    <>
      <div
        ref={area}
        className={className}
        style={{ "--reader-body-zoom": zoom / 100 } as CSSProperties}
      >
        {children}
      </div>
      <div
        className={footerStart ? "reader-zoom has-footer-start" : "reader-zoom"}
      >
        {footerStart && (
          <div className="reader-footer-start">{footerStart}</div>
        )}
        <div
          className="reader-zoom-controls"
          role="group"
          aria-label={t("reader.bodyZoom")}
        >
          <Tooltip placement="top" label={t("reader.zoomOut")}>
            <Button
              variant="icon"
              aria-label={t("reader.zoomOut")}
              disabled={zoom <= MIN}
              onClick={() => changeZoom(zoom - STEP)}
            >
              <Icon name="minus" size={14} />
            </Button>
          </Tooltip>
          <Input
            type="range"
            variant="plain"
            min={MIN}
            max={MAX}
            step={STEP}
            value={zoom}
            aria-label={t("reader.bodyZoom")}
            aria-valuetext={zoom + "%"}
            onChange={(event) => changeZoom(event.currentTarget.valueAsNumber)}
          />
          <Tooltip placement="top" label={t("reader.zoomIn")}>
            <Button
              variant="icon"
              aria-label={t("reader.zoomIn")}
              disabled={zoom >= MAX}
              onClick={() => changeZoom(zoom + STEP)}
            >
              <Icon name="plus" size={14} />
            </Button>
          </Tooltip>
          <Tooltip placement="top" label={t("reader.resetZoom")}>
            <Button
              variant="plain"
              className="reader-zoom-percent"
              aria-label={t("reader.resetZoom")}
              onClick={() => changeZoom(DEFAULT)}
            >
              {zoom}%
            </Button>
          </Tooltip>
        </div>
        {footerEndRef && (
          <div className="reader-footer-end" ref={footerEndRef} />
        )}
      </div>
    </>
  );
}
