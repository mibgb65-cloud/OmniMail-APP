// 以视口上半部正在阅读的段落或表格单元格为锚点，抵消缩放后上方内容的重排。
export function captureReadingPosition(area: HTMLElement | null) {
  const viewport = area?.querySelector<HTMLElement>(
    ".reader-scroll .fade-scroll-viewport",
  );
  if (!viewport?.scrollTop) return;
  const rect = viewport.getBoundingClientRect();
  const x = rect.left + rect.width / 2;
  const y = rect.top + rect.height / 3;
  const hit = document.elementFromPoint?.(x, y);
  if (!hit || !viewport.contains(hit) || !hit.closest(".thread-body")) return;
  const target = hit.shadowRoot?.elementFromPoint?.(x, y) ?? hit;
  const block =
    target.closest(
      "p, td, th, li, pre, blockquote, .mail-html-inner, .thread-body",
    ) ?? target;
  const before = block.getBoundingClientRect();
  if (!before.height) return;
  const fraction = (y - before.top) / before.height;
  return () => {
    if (!block.isConnected) return;
    const after = block.getBoundingClientRect();
    viewport.scrollTop += after.top + fraction * after.height - y;
  };
}
