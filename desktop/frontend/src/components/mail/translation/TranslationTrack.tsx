import { useLayoutEffect, useRef } from "react";
import type { BannerPhase } from "./bannerProgress";
import { translationPercent } from "./translationProgress";

export function TranslationTrack({
  phase,
  done,
  total,
  cached,
}: {
  phase: BannerPhase;
  done: number;
  total: number;
  cached: boolean;
}) {
  const prev = useRef(phase);
  const track = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (track.current)
      track.current.dataset.flash = String(
        prev.current === "pending" && phase === "complete" && !cached,
      );
    prev.current = phase;
  }, [phase, cached]);
  return (
    <div ref={track} className="translation-track" aria-hidden="true">
      <i style={{ width: `${translationPercent(done, total)}%` }} />
    </div>
  );
}
