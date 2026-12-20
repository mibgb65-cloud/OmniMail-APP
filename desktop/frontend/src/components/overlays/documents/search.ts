import { useCallback, useEffect, useState, type RefObject } from "react";
import { pageText, type Preview } from "./model";

interface Hit {
  page: number;
  ordinal: number;
}
const limit = 2000;

function rangesFor(root: HTMLElement, query: string) {
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  const matches: Range[] = [];
  let node: Node | null;
  while ((node = walker.nextNode()) && matches.length < limit) {
    if (node.parentElement?.closest("[data-skip-find]")) continue;
    const line = (node.nodeValue ?? "").toLowerCase();
    for (
      let pos = line.indexOf(query);
      pos !== -1 && matches.length < limit;
      pos = line.indexOf(query, pos + query.length)
    ) {
      const range = new Range();
      if (pos + query.length > (node.nodeValue?.length ?? 0)) break;
      range.setStart(node, pos);
      range.setEnd(node, pos + query.length);
      matches.push(range);
    }
  }
  return matches;
}

async function find(
  content: Preview,
  query: string,
  root: HTMLElement,
  signal: AbortSignal,
) {
  const hits: Hit[] = [];
  const count = content.pdf?.numPages ?? content.pages.length;
  if (count === 1 && !content.pdf)
    return rangesFor(root, query).map((_, ordinal) => ({ page: 0, ordinal }));
  for (let page = 0; page < count && hits.length < limit; page++) {
    signal.throwIfAborted();
    let lines: string[];
    if (content.pdf) {
      const pdfPage = await content.pdf.getPage(page + 1);
      const text = await pdfPage.getTextContent();
      lines = text.items.flatMap((item) => ("str" in item ? [item.str] : []));
    } else lines = [pageText(content.pages[page])];
    let ordinal = 0;
    for (const raw of lines) {
      const line = raw.toLowerCase();
      for (
        let pos = line.indexOf(query);
        pos !== -1 && hits.length < limit;
        pos = line.indexOf(query, pos + query.length)
      )
        hits.push({ page, ordinal: ordinal++ });
    }
  }
  return hits;
}

export function useFind(
  content: Preview,
  root: RefObject<HTMLDivElement | null>,
  page: number,
  go: (page: number) => void,
) {
  const [value, setValue] = useState("");
  const query = value.trim().toLowerCase();
  const [hits, setHits] = useState<Hit[]>([]);
  const [index, setIndex] = useState(0);
  const [busy, setBusy] = useState(false);
  const [version, setVersion] = useState(0);
  const rendered = useCallback(() => setVersion((v) => v + 1), []);
  const current = hits[index];
  function change(next: string) {
    setValue(next);
    setHits([]);
    setIndex(0);
    setBusy(!!next.trim());
  }
  function step(delta: number) {
    if (!hits.length) return;
    let next = (index + delta + hits.length) % hits.length;
    if (current.page !== page) {
      next =
        delta > 0
          ? Math.max(
              0,
              hits.findIndex((hit) => hit.page >= page),
            )
          : hits.filter((hit) => hit.page <= page).length - 1;
      if (next < 0) next = hits.length - 1;
    }
    setIndex(next);
    go(hits[next].page);
  }
  useEffect(() => {
    if (!query) return;
    const request = new AbortController();
    const timer = window.setTimeout(() => {
      if (!root.current) return;
      void find(content, query, root.current, request.signal)
        .then((result) => {
          if (request.signal.aborted) return;
          setHits(result);
          if (result.length) go(result[0].page);
        })
        .catch(() => {})
        .finally(() => {
          if (!request.signal.aborted) setBusy(false);
        });
    }, 170);
    return () => {
      request.abort();
      window.clearTimeout(timer);
    };
  }, [content, query, root, go, value]);
  useEffect(() => {
    const node = root.current;
    if (!query || !node || busy) return;
    const ranges = rangesFor(node, query);
    const active = current?.page === page ? ranges[current.ordinal] : undefined;
    const target = active?.startContainer.parentElement;
    if (typeof Highlight !== "undefined" && CSS.highlights) {
      CSS.highlights.set("doc-hits", new Highlight(...ranges));
      if (active) CSS.highlights.set("doc-current", new Highlight(active));
    } else target?.classList.add("doc-match");
    if (target && active) {
      const rect = active.getBoundingClientRect?.();
      const view = node.getBoundingClientRect();
      if (rect && rect.height) {
        node.scrollBy({
          top: rect.top - view.top - node.clientHeight / 2,
          left:
            rect.left < view.left + 40 || rect.right > view.right
              ? rect.left - view.left - node.clientWidth / 2
              : 0,
        });
      } else target.scrollIntoView?.({ block: "center", inline: "nearest" });
    }
    return () => {
      target?.classList.remove("doc-match");
      globalThis.CSS?.highlights?.delete("doc-hits");
      globalThis.CSS?.highlights?.delete("doc-current");
    };
  }, [root, current, page, query, busy, version]);
  return {
    value,
    change,
    step,
    busy,
    rendered,
    count: hits.length,
    position: current?.page === page ? index + 1 : "–",
  };
}
