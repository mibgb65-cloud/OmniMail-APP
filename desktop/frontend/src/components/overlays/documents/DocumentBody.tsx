import { lazy, memo, Suspense } from "react";
import Markdown from "react-markdown";
import { useI18n } from "../../../i18n";
import { aiMarkdownOptions } from "../../ai/aiMarkdownOptions";
import { columnName, type Preview, type PreviewBlock } from "./model";

const PdfPage = lazy(() => import("./pdf/PdfPage"));

function DataGrid({
  rows,
  sheet = false,
}: {
  rows: string[][];
  sheet?: boolean;
}) {
  const count = rows.reduce((max, row) => Math.max(max, row.length), 0);
  const cols = Array.from({ length: count }, (_, n) => columnName(n));
  return (
    <table className={sheet ? "doc-grid" : "doc-table"}>
      {sheet && (
        <thead data-skip-find>
          <tr>
            <th />
            {cols.map((col) => (
              <th key={col} scope="col">
                {col}
              </th>
            ))}
          </tr>
        </thead>
      )}
      <tbody>
        {rows.map((row, n) => (
          <tr key={n}>
            {sheet && (
              <th scope="row" data-skip-find>
                {n + 1}
              </th>
            )}
            {row.map((cell, i) => (
              <td
                key={i}
                data-number={/^[+-]?[\d,.]+%?$/.test(cell) || undefined}
              >
                {cell}
              </td>
            ))}
            {sheet && row.length < count && <td colSpan={count - row.length} />}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Block({ block }: { block: PreviewBlock }) {
  switch (block.type) {
    case "heading":
      return <h2>{block.text}</h2>;
    case "subheading":
      return <h3>{block.text}</h3>;
    case "list":
      return <p className="doc-bullet">{block.text}</p>;
    case "table":
      return (
        <div className="doc-table-wrap">
          <DataGrid rows={block.rows ?? []} />
        </div>
      );
    case "image":
      return /^data:image\/(png|jpeg);base64,/.test(block.image ?? "") ? (
        <img alt="" loading="lazy" decoding="async" src={block.image} />
      ) : null;
    default:
      return <p>{block.text}</p>;
  }
}

interface Props {
  content: Preview;
  index: number;
  zoom: number;
  rotation: number;
  onRendered: () => void;
}

export const DocumentBody = memo(function DocumentBody({
  content,
  index,
  zoom,
  rotation,
  onRendered,
}: Props) {
  const { t } = useI18n();
  const page = content.pages[index];
  if (content.pdf)
    return (
      <Suspense
        fallback={
          <div className="doc-message">{t("documentPreview.loading")}</div>
        }
      >
        <PdfPage
          key={index}
          pdf={content.pdf}
          index={index}
          zoom={zoom}
          rotation={rotation}
          onRendered={onRendered}
        />
      </Suspense>
    );
  if (!page?.blocks?.length && !page?.rows?.length && !page?.text?.trim())
    return (
      <div className="doc-message" data-skip-find>
        {t("documentPreview.empty")}
      </div>
    );
  if (content.kind === "sheet")
    return <DataGrid rows={page.rows ?? []} sheet />;
  if (content.kind === "archive")
    return (
      <div className="doc-paper doc-archive">
        <table className="doc-table">
          <thead data-skip-find>
            <tr>
              <th>{t("documentPreview.entry")}</th>
              <th>{t("documentPreview.bytes")}</th>
            </tr>
          </thead>
          <tbody>
            {page.rows?.map(([path, bytes], i) => (
              <tr key={i}>
                <td>{path}</td>
                <td data-number>{Number(bytes).toLocaleString()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  return (
    <article className={`doc-paper doc-${content.kind}`}>
      {content.kind === "markdown" ? (
        <Markdown {...aiMarkdownOptions}>{page.text ?? ""}</Markdown>
      ) : page.text ? (
        <div className="doc-plain">{page.text}</div>
      ) : (
        page.blocks?.map((block, n) => <Block key={n} block={block} />)
      )}
    </article>
  );
});
