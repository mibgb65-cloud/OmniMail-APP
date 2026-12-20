import { useId, useState } from "react";
import Markdown from "react-markdown";
import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import { aiMarkdownOptions } from "./aiMarkdownOptions";
import { AgentCollapseChevron } from "./AgentCollapsePanel";
import { AgentThinkingIndicator } from "./AgentThinkingIndicator";

// 旧记录有时把连续的加粗标题拼在了一起。只修复标题之间缺失的换行。
function summaryMarkdown(text: string) {
  return text.replace(/(\*\*[^*\n]+\*\*)(?=\*\*[^*\n]+\*\*)/g, "$1\n\n");
}

export function ReasoningBlock({
  text,
  running,
}: {
  text?: string;
  running: boolean;
}) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const id = useId();
  if (!text?.trim()) {
    return running ? <AgentThinkingIndicator /> : null;
  }
  return (
    <div className="agent-reasoning-box">
      <Button
        variant="plain"
        className="agent-reasoning-toggle"
        aria-expanded={open}
        aria-controls={id}
        onClick={() => setOpen((prev) => !prev)}
      >
        {running ? (
          <span className="agent-thinking-label">
            {t("agentCopilot.reasoningRunning")}
          </span>
        ) : (
          t("agentCopilot.reasoningDone")
        )}
        <AgentCollapseChevron open={open} />
      </Button>
      <div
        id={id}
        hidden={!open}
        className="agent-reasoning-body ai-markdown selectable"
      >
        {open && (
          <Markdown {...aiMarkdownOptions}>{summaryMarkdown(text)}</Markdown>
        )}
      </div>
    </div>
  );
}
