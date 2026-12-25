import { memo } from "react";
import Markdown from "react-markdown";
import { aiMarkdownOptions } from "./aiMarkdownOptions";

export const AiMarkdown = memo(function AiMarkdown({
  text,
  className = "ai-markdown selectable",
  streaming,
}: {
  text: string;
  className?: string;
  streaming?: boolean;
}) {
  return (
    <div className={className} data-streaming={streaming}>
      <Markdown {...aiMarkdownOptions}>{text}</Markdown>
    </div>
  );
});
