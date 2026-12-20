import { Skeleton } from "../ui/skeleton";

import { WorkBuddyReaderFooter } from "./WorkBuddyReaderChrome";

type LoadingProps = Pick<
  React.ComponentProps<typeof WorkBuddyReaderFooter>,
  "lastSyncedAt" | "canCopyMailbox" | "onCopyMailbox"
>;

export function WorkBuddyReaderSkeleton(props: LoadingProps) {
  return (
    <section className="panel-card mail-reader-pane wb-reader-pane">
      <div className="wb-reader-skeleton" aria-busy="true">
        <Skeleton style={{ width: "56%", height: 20 }} />
        <Skeleton style={{ width: "38%", height: 13 }} />
        <Skeleton style={{ width: "92%", height: 120 }} />
      </div>
      <WorkBuddyReaderFooter
        {...props}
        canReply={false}
        onReplyViaRegular={() => undefined}
      />
    </section>
  );
}
