// 已加载的正文图片与本机附件共用一个浮层，避免多张图同时争抢焦点。
let dismissCurrent: (() => void) | undefined;

function placePreview(anchor: HTMLElement, popup: HTMLElement) {
  const r = anchor.getBoundingClientRect();
  const gap = 12;
  const width = popup.offsetWidth,
    height = popup.offsetHeight;
  const right = innerWidth - r.right,
    left = r.left;
  const below = innerHeight - r.bottom;
  let x = r.left + (r.width - width) / 2,
    y = r.top + (r.height - height) / 2;
  if (Math.max(left, right) >= width + gap * 2) {
    x = right >= left ? r.right + gap : r.left - width - gap;
  } else {
    y = below >= r.top ? r.bottom + gap : r.top - height - gap;
  }
  const fit = (v: number, max: number) => Math.max(gap, Math.min(v, max - gap));
  const px = fit(x, innerWidth - width),
    py = fit(y, innerHeight - height);
  popup.style.left = px + "px";
  popup.style.top = py + "px";
  popup.style.transformOrigin = `${Math.min(width, Math.max(0, r.left + r.width / 2 - px))}px ${Math.min(height, Math.max(0, r.top + r.height / 2 - py))}px`;
}

export function scheduleImagePeek(anchor: HTMLElement, src: string) {
  dismissCurrent?.();
  if (
    !src ||
    !anchor.isConnected ||
    document.querySelector(".lightbox-backdrop")
  )
    return;
  // 已能清楚阅读的大图直接点击放大，悬停预览只为可明显放大的缩略图出现。
  if (
    anchor instanceof HTMLImageElement &&
    anchor.naturalWidth &&
    anchor.naturalHeight
  ) {
    const size = anchor.getBoundingClientRect();
    const scale = Math.min(
      1,
      540 / anchor.naturalWidth,
      (innerWidth * 0.54) / anchor.naturalWidth,
      460 / anchor.naturalHeight,
      (innerHeight * 0.56) / anchor.naturalHeight,
    );
    if (
      anchor.naturalWidth * scale <= size.width + 24 &&
      anchor.naturalHeight * scale <= size.height + 24
    )
      return;
  }
  const life = new AbortController();
  const { signal } = life;
  let observer: MutationObserver | undefined;
  let popup: HTMLElement | undefined;
  let timer = 0;
  const dismiss = () => {
    if (signal.aborted) return;
    life.abort();
    clearTimeout(timer);
    observer?.disconnect();
    if (dismissCurrent === dismiss) dismissCurrent = undefined;
    if (!popup) return;
    const el = popup;
    if (
      !el.dataset.visible ||
      matchMedia("(prefers-reduced-motion: reduce)").matches
    ) {
      el.remove();
      return;
    }
    el.dataset.visible = "false";
    window.setTimeout(() => el.remove(), 125);
  };
  dismissCurrent = dismiss;
  for (const event of [
    "pointerleave",
    "pointercancel",
    "pointerdown",
    "dragstart",
  ])
    anchor.addEventListener(event, dismiss, { signal });
  for (const event of ["resize", "blur", "keydown", "pointerdown", "wheel"])
    window.addEventListener(event, dismiss, { capture: true, signal });
  window.addEventListener(
    "scroll",
    () => {
      if (popup || !anchor.matches(":hover")) dismiss();
    },
    { capture: true, signal },
  );
  document.addEventListener("visibilitychange", dismiss, { signal });
  timer = window.setTimeout(() => {
    if (!anchor.isConnected || !anchor.matches(":hover")) return dismiss();
    const image = new Image();
    popup = image;
    image.className = "mail-image-peek";
    image.setAttribute("aria-hidden", "true");
    image.alt = "";
    image.decoding = "async";
    image.referrerPolicy = "no-referrer";
    image.addEventListener("error", dismiss, { signal });
    image.addEventListener(
      "load",
      () => {
        if (!anchor.isConnected || !anchor.matches(":hover")) return dismiss();
        document.body.append(image);
        placePreview(anchor, image);
        image.dataset.visible = "true";
      },
      { signal, once: true },
    );
    image.src = src;
    observer = new MutationObserver(() => {
      if (!anchor.isConnected) dismiss();
    });
    observer.observe(document.body, { childList: true, subtree: true });
  }, 320);
  return dismiss;
}

export function cancelImagePeek() {
  dismissCurrent?.();
}
