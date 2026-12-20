import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type CSSProperties,
} from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { DocumentBody } from "./DocumentBody";
import { PreviewToolbar } from "./PreviewToolbar";
import { useFind } from "./search";
import { pageText, type Preview } from "./model";

export function DocumentViewer({ content }: { content: Preview }) {
  const { toastStore } = useApp();
  const { t } = useI18n();
  const [page, setPage] = useState(0);
  const [zoom, setZoom] = useState(100);
  const [rotation, setRotation] = useState(0);
  const [freeze, setFreeze] = useState(false);
  const viewport = useRef<HTMLDivElement>(null);
  const tabs = useRef<HTMLDivElement>(null);
  const count = content.pdf?.numPages ?? content.pages.length;
  const go = useCallback(
    (next: number) => {
      if (next < 0 || next >= count) return;
      setPage(next);
      if (viewport.current) {
        viewport.current.scrollTop = 0;
        viewport.current.scrollLeft = 0;
      }
    },
    [count],
  );
  const find = useFind(content, viewport, page, go);
  const searchInput = useRef<HTMLInputElement>(null);
  const isSheet = content.kind === "sheet";
  const rows = content.pages[page]?.rows;
  useEffect(() => {
    tabs.current
      ?.querySelector('[aria-current="page"]')
      ?.scrollIntoView?.({ block: "nearest", inline: "nearest" });
  }, [page]);
  useEffect(() => {
    const keydown = (event: KeyboardEvent) => {
      if (event.isComposing || event.defaultPrevented) return;
      if (event.ctrlKey || event.metaKey) {
        if (event.key.toLowerCase() === "f") {
          event.preventDefault();
          searchInput.current?.select();
          return;
        }
        if (["+", "=", "-", "0"].includes(event.key)) {
          event.preventDefault();
          setZoom((value) =>
            event.key === "0"
              ? 100
              : Math.min(
                  240,
                  Math.max(60, value + (event.key === "-" ? -10 : 10)),
                ),
          );
        }
      } else if (
        count > 1 &&
        !event.altKey &&
        !(event.target instanceof HTMLInputElement)
      ) {
        if (event.key === "ArrowRight" || event.key === "ArrowLeft") {
          if (isSheet) return;
          event.preventDefault();
          go(page + (event.key === "ArrowRight" ? 1 : -1));
        }
      }
    };
    window.addEventListener("keydown", keydown);
    return () => window.removeEventListener("keydown", keydown);
  }, [count, page, go, isSheet, searchInput]);
  async function copy() {
    const body =
      content.pdf || content.kind === "markdown"
        ? viewport.current?.innerText
        : pageText(content.pages[page]);
    if (!body?.trim()) {
      toastStore.pushToast({ tone: "info", title: t("documentPreview.empty") });
      return;
    }
    try {
      await navigator.clipboard.writeText(body);
      toastStore.pushToast({
        tone: "success",
        title: t("documentPreview.copied"),
      });
    } catch {
      toastStore.pushToast({
        tone: "danger",
        title: t("documentPreview.copyFailed"),
      });
    }
  }
  return (
    <>
      <PreviewToolbar
        inputRef={searchInput}
        find={find}
        page={page}
        count={count}
        freeze={isSheet ? freeze : undefined}
        toggleFreeze={() => setFreeze(!freeze)}
        go={go}
        zoom={zoom}
        setZoom={setZoom}
        rotate={
          content.pdf ? () => setRotation((r) => (r + 90) % 360) : undefined
        }
        copy={() => void copy()}
      />
      <div
        className="doc-viewport selectable"
        role="region"
        aria-label={t("overlays.attPreviewScrollLabel")}
        ref={viewport}
        data-kind={content.kind}
        data-freeze={isSheet && freeze}
        style={{ "--doc-size": zoom / 100 } as CSSProperties}
        tabIndex={0}
      >
        <DocumentBody
          content={content}
          index={page}
          zoom={zoom}
          rotation={rotation}
          onRendered={find.rendered}
        />
      </div>
      <div className="doc-status">
        {isSheet && (
          <div ref={tabs} className="doc-tabs">
            {content.pages.map((item, i) => (
              <Button
                key={i}
                variant="plain"
                aria-current={i === page ? "page" : undefined}
                onClick={() => go(i)}
              >
                {item.name || t("documentPreview.sheet", { n: i + 1 })}
              </Button>
            ))}
          </div>
        )}
        {content.truncated && (
          <span className="doc-truncated">
            <Icon name="info" size={13} />
            {t("documentPreview.truncated")}
          </span>
        )}
        {!isSheet && (
          <span className="doc-mode">
            <Icon name="lock" size={13} />
            {t(
              content.kind === "summary"
                ? "documentPreview.summary"
                : "documentPreview.readOnly",
            )}
          </span>
        )}
        <span>
          {isSheet
            ? t("documentPreview.dimensions", {
                rows: rows?.length ?? 0,
                columns: rows?.reduce((m, r) => Math.max(m, r.length), 0) ?? 0,
              })
            : content.kind === "slides"
              ? t("documentPreview.slide", { n: page + 1, total: count })
              : content.pdf
                ? t("documentPreview.pages", { n: page + 1, total: count })
                : content.kind === "archive"
                  ? t("documentPreview.files", { n: rows?.length ?? 0 })
                  : t("documentPreview.chars", {
                      n: pageText(content.pages[page]).length.toLocaleString(),
                    })}
        </span>
      </div>
    </>
  );
}
