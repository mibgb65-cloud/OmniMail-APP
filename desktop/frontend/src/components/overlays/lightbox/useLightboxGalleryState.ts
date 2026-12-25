import { useState } from "react";
import type { LightboxImageItem } from "../../../types/ui";

export function useLightboxGalleryState(
  images: LightboxImageItem[],
  initialIndex: number,
  onResetViewport: () => void,
) {
  const [index, setIndex] = useState(() =>
    Math.min(Math.max(0, initialIndex), Math.max(0, images.length - 1)),
  );
  const [failedId, setFailedId] = useState<string>();
  const [retryTick, setRetryTick] = useState(0);
  const current = images[index];
  function goTo(next: number) {
    if (!images.length) return;
    const target = ((next % images.length) + images.length) % images.length;
    if (target === index) return;
    setIndex(target);
    setFailedId(undefined);
    setRetryTick(0);
    onResetViewport();
  }
  const url = current?.src ?? "";
  const imgSrc =
    retryTick > 0 && !/^(data:|blob:)/i.test(url)
      ? url + (url.includes("?") ? "&" : "?") + "lb=" + retryTick
      : url;
  return {
    index,
    current,
    imgSrc,
    retryTick,
    goTo,
    isFailed: !!current && current.id === failedId,
    markCurrentFailed: () => setFailedId(current?.id),
    retryCurrent: () => {
      setFailedId(undefined);
      setRetryTick((tick) => tick + 1);
    },
  };
}
