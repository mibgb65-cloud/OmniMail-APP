import { lazy, Suspense, type ComponentProps } from "react";
import { Skeleton } from "../ui/skeleton";

const RichEditor = lazy(async () => ({
  default: (await import("./ComposeRichEditor")).ComposeRichEditor,
}));

export function LazyComposeEditor(props: ComponentProps<typeof RichEditor>) {
  return (
    <Suspense
      fallback={
        <div className="compose-rich-wrap" aria-busy="true">
          <Skeleton className="compose-editor-loading" />
        </div>
      }
    >
      <RichEditor {...props} />
    </Suspense>
  );
}
