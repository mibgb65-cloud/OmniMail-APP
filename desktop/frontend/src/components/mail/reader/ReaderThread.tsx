import { useMemo } from "react";
import { useApp } from "../../../state/AppContext";
import { selectedThreadMessage } from "../../../state/mailReadingPolicy";
import type { MailItem } from "../../../types/mail";
import type { DarkHtmlMode } from "../../../types/settings";
import { useTranslation } from "../translation/TranslationContext";
import { ReaderThreadCard } from "./ReaderThreadCard";

export function ReaderThread({
  selectedMail,
  htmlThemeMode,
}: {
  selectedMail: MailItem;
  htmlThemeMode: DarkHtmlMode;
}) {
  const { workspace } = useApp();
  const t = useTranslation();
  const content = t.result?.content;
  const messages = selectedMail.messages;
  const oldestFirst = workspace.settings.threadOrder === "asc";
  const thread = useMemo(() => {
    if (!messages || oldestFirst || messages.length < 2) return messages;
    return [...messages].reverse();
  }, [messages, oldestFirst]);
  const translation = useMemo(
    () =>
      content && t.mode !== "original"
        ? {
            mode: t.mode,
            segments: content.segments,
            target: content.target,
            animateNew: t.animateNew,
            streaming: t.pending,
          }
        : undefined,
    [content, t.mode, t.animateNew, t.pending],
  );

  const selected = selectedThreadMessage(selectedMail);
  return (
    <>
      {thread?.map((msg) => (
        <ReaderThreadCard
          key={msg.id}
          mail={selectedMail}
          msg={msg}
          theme={workspace.settings.theme}
          htmlThemeMode={htmlThemeMode}
          translation={msg.id === selectedMail.id ? translation : undefined}
          isSelected={msg === selected}
        />
      ))}
    </>
  );
}
