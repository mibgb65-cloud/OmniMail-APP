import { ChatContextSidebar } from "./ChatContextSidebar";
import { ChatListPane } from "./ChatListPane";
import { ChatStreamPane } from "./ChatStreamPane";

export function ChatWorkspaceView({
  readOnlyExit = false,
}: {
  readOnlyExit?: boolean;
}) {
  return (
    <>
      <ChatListPane readOnlyExit={readOnlyExit} />
      <ChatStreamPane />
      <ChatContextSidebar />
    </>
  );
}
