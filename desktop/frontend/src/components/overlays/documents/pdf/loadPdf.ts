import {
  getDocument,
  GlobalWorkerOptions,
} from "pdfjs-dist/legacy/build/pdf.mjs";
import worker from "pdfjs-dist/legacy/build/pdf.worker.min.mjs?url";

GlobalWorkerOptions.workerSrc = worker;
export function loadPdf(bytes: ArrayBuffer, signal: AbortSignal) {
  const base = new URL(
    import.meta.env.DEV ? "/node_modules/pdfjs-dist/" : "./pdf-assets/",
    document.baseURI,
  ).href;
  const task = getDocument({
    data: new Uint8Array(bytes),
    cMapUrl: base + "cmaps/",
    standardFontDataUrl: base + "standard_fonts/",
    wasmUrl: base + "wasm/",
    iccUrl: base + "iccs/",
    useWorkerFetch: false,
    enableXfa: false,
    maxImageSize: 32_000_000,
    canvasMaxAreaInBytes: 64_000_000,
    verbosity: 0,
  });
  signal.addEventListener(
    "abort",
    () => {
      void task.destroy().catch(() => {});
    },
    { once: true },
  );
  return task.promise;
}
