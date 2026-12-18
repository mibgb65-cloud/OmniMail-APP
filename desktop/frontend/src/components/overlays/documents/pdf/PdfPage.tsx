import { useEffect, useRef, useState } from "react";
import type { PDFDocumentProxy } from "pdfjs-dist";
import { TextLayer } from "pdfjs-dist/legacy/build/pdf.mjs";
import { useI18n } from "../../../../i18n";
import { AsyncStateGlyph } from "../../../common/AsyncStateGlyph";

interface Props {
  pdf: PDFDocumentProxy;
  index: number;
  zoom: number;
  rotation: number;
  onRendered: () => void;
}

export default function PdfPage({
  pdf,
  index,
  zoom,
  rotation,
  onRendered,
}: Props) {
  const ref = useRef<HTMLDivElement>(null);
  const [status, setStatus] = useState<"busy" | "ready" | "failed">("busy");
  const { t } = useI18n();
  useEffect(() => {
    const host = ref.current!;
    let disposed = false;
    let cancel: (() => void) | undefined;
    let lastWidth = 0;
    async function draw() {
      const width = host.clientWidth;
      if (!width || width === lastWidth) return;
      lastWidth = width;
      cancel?.();
      let stale = false;
      cancel = () => {
        stale = true;
      };
      const page = await pdf.getPage(index + 1);
      if (disposed || stale) return;
      const angle = (page.rotate + rotation) % 360;
      const original = page.getViewport({ scale: 1, rotation: angle });
      const scale = (Math.min(width, 1100) * zoom) / 100 / original.width;
      const viewport = page.getViewport({ scale, rotation: angle });
      const ratio = Math.min(
        window.devicePixelRatio || 1,
        2,
        8192 / Math.max(viewport.width, viewport.height),
        Math.sqrt(12_000_000 / (viewport.width * viewport.height)),
      );
      const canvas = document.createElement("canvas");
      canvas.width = Math.ceil(viewport.width * ratio);
      canvas.height = Math.ceil(viewport.height * ratio);
      canvas.style.width = viewport.width + "px";
      canvas.style.height = viewport.height + "px";
      const paper = document.createElement("div");
      paper.className = "doc-pdf-paper";
      paper.style.width = viewport.width + "px";
      paper.style.setProperty(
        "--total-scale-factor",
        String(scale * page.userUnit),
      );
      const layer = document.createElement("div");
      layer.className = "doc-pdf-layer";
      paper.append(canvas, layer);
      const render = page.render({
        canvas,
        viewport,
        transform: [ratio, 0, 0, ratio, 0, 0],
      });
      const text = new TextLayer({
        textContentSource: page.streamTextContent(),
        container: layer,
        viewport,
      });
      // PDF.js 的文字层在原始坐标系排版，页面旋转后再同步变换。
      const unrotated = page.getViewport({ scale, rotation: 0 });
      layer.style.width = unrotated.width + "px";
      layer.style.height = unrotated.height + "px";
      cancel = () => {
        stale = true;
        render.cancel();
        text.cancel();
      };
      try {
        await Promise.all([
          render.promise,
          text.render().catch(() => layer.replaceChildren()),
        ]);
        if (disposed || stale) return;
        host.replaceChildren(paper);
        setStatus("ready");
        onRendered();
      } catch {
        if (!disposed && !stale) setStatus("failed");
      }
    }
    const redraw = () =>
      void draw().catch(() => {
        if (!disposed) setStatus("failed");
      });
    const observer = new ResizeObserver(redraw);
    observer.observe(host);
    redraw();
    return () => {
      disposed = true;
      observer.disconnect();
      cancel?.();
      host.replaceChildren();
    };
  }, [pdf, index, rotation, zoom, onRendered]);
  return (
    <>
      {status !== "ready" && (
        <div className="doc-message" role="status">
          {status === "busy" ? (
            <AsyncStateGlyph status="loading" size={28} />
          ) : (
            t("documentPreview.invalid")
          )}
        </div>
      )}
      <div ref={ref} className="doc-pdf" />
    </>
  );
}
