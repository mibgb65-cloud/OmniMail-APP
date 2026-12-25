import { Kbd } from "../ui/kbd";
import { Button } from "../ui/button";
import { useLayoutEffect, useRef } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { countInlineAiChars, type InlineAiPhase } from "./composeInlineAiLogic";

interface ComposeInlineAiPreviewProps {
  phase: Exclude<InlineAiPhase, "idle">;
  preview: string;
  stopped: boolean;
  canRegenerate: boolean;
  onStop: () => void;
  onReplace: () => void;
  onAppend: () => void;
  onRegenerate: () => void;
  onDiscard: () => void;
}

export function ComposeInlineAiPreview({
  phase,
  preview,
  stopped,
  canRegenerate,
  onStop,
  onReplace,
  onAppend,
  onRegenerate,
  onDiscard,
}: ComposeInlineAiPreviewProps) {
  const { t } = useI18n();
  const viewportRef = useRef<HTMLDivElement>(null);
  const autoFollowRef = useRef(true);
  const prevBusyRef = useRef(false);

  useLayoutEffect(() => {
    const isBusy = phase === "warmup" || phase === "streaming";
    if (isBusy && !prevBusyRef.current) {
      autoFollowRef.current = true;
    }
    prevBusyRef.current = isBusy;

    const el = viewportRef.current;
    if (el && phase === "streaming" && autoFollowRef.current) {
      el.scrollTop = el.scrollHeight;
    }
  }, [phase, preview]);

  const busy = phase !== "completed";
  const streaming = phase === "streaming";
  let heading = t(
    stopped ? "compose.stoppedStatus" : "compose.previewDraftPill",
  );
  if (phase === "warmup") heading = t("compose.thinkingStatus");
  if (streaming)
    heading = t("compose.streamingCountStatus", {
      count: countInlineAiChars(preview),
    });

  return (
    <section
      className="cia-preview-shell"
      aria-label={t("compose.previewDraftPill")}
    >
      <div className="cia-preview-head">
        <strong
          className="cia-preview-title"
          role="status"
          aria-live={streaming ? "off" : "polite"}
        >
          {busy && <i className="cia-dot-pulse" aria-hidden="true" />}
          {heading}
        </strong>
        {busy && (
          <Button
            variant="secondary"
            size="sm"
            className="cia-stop-btn"
            onClick={onStop}
            title={t("compose.escToStopHint")}
          >
            <Icon name="square" size={14} />
            {t("compose.stopGeneratingBtn")}
            <Kbd>Esc</Kbd>
          </Button>
        )}
      </div>
      {phase === "warmup" ? (
        <div className="cia-skeleton-box" aria-hidden="true">
          <div className="cia-skeleton-line w-92" />
          <div className="cia-skeleton-line w-78" />
          <div className="cia-skeleton-line w-54" />
        </div>
      ) : (
        <FadeScroll
          className="cia-preview-scroll"
          surface="--bg-surface"
          label={t("compose.previewDraftPill")}
          viewportProps={{
            ref: viewportRef,
            onScroll: () => {
              const el = viewportRef.current;
              if (el) {
                autoFollowRef.current =
                  el.scrollHeight - el.scrollTop - el.clientHeight <= 24;
              }
            },
          }}
        >
          <div className="cia-preview-text selectable">
            {preview}
            {streaming && (
              <span className="cia-stream-caret" aria-hidden="true" />
            )}
          </div>
        </FadeScroll>
      )}
      {!busy && (
        <div className="cia-preview-actions">
          <Button size="sm" onClick={onReplace}>
            <Icon name="check" size={14} />
            {t("compose.replaceCurrentBodyBtn")}
          </Button>
          <Button variant="secondary" size="sm" onClick={onAppend}>
            <Icon name="plus" size={14} />
            {t("compose.appendToEndBtn")}
          </Button>
          {canRegenerate && (
            <Button variant="ghost" size="sm" onClick={onRegenerate}>
              <Icon name="refresh" size={14} />
              {t("compose.regenerateBtn")}
            </Button>
          )}
          <Button
            variant="ghost"
            size="sm"
            className="cia-discard-btn"
            onClick={onDiscard}
          >
            {t("compose.discardAiBtn")}
          </Button>
        </div>
      )}
    </section>
  );
}
