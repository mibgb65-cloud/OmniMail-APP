import { Button } from "../../ui/button";
import { Fragment, useMemo, type MouseEvent } from "react";
import { getCurrentLanguage, useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { linkifyPlainText } from "../reader/linkifyPlainText";
import { SafeMailHtmlView } from "../reader/SafeMailHtmlView";
import {
  useReaderImageHandlers,
  useReaderLinkHandlers,
} from "../reader/useReaderLinkHandlers";
import type { BodyTranslation } from "../translation/translatedText";

export function ChatBubbleBodyContent({
  bubble,
  isRichMode,
  paragraphs,
  onOpenOriginal,
}: {
  bubble: ChatBubble;
  isRichMode: boolean;
  paragraphs: string[];
  onOpenOriginal: () => void;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const chat = useChatView();
  const isDanger = bubble.securityWarning?.level === "danger";
  const { onMailto, onExternalLink } = useReaderLinkHandlers(isDanger);
  const { onOpenImage, onRetryInlineCid } = useReaderImageHandlers(
    bubble.attachments,
  );

  const hasHtml = Boolean(bubble.hasBodyHtml || bubble.bodyHtml);
  const unlockedHtml = chat.unlockedHtmlByMailId[bubble.id];
  const lazyHtml = chat.lazyHtmlByMailId?.[bubble.id];
  const lazyFlags = chat.lazyRemoteFlagsByMailId?.[bubble.id];
  const loadingHtml = Boolean(chat.loadingHtmlMailIds?.[bubble.id]);
  const effectiveHtml = unlockedHtml || lazyHtml || bubble.bodyHtml || "";
  const hasRemoteImages = Boolean(
    bubble.hasRemoteImages || lazyFlags?.hasRemoteImages,
  );
  const remoteAllowed = Boolean(
    bubble.remoteImagesAllowed ||
    lazyFlags?.remoteImagesAllowed ||
    unlockedHtml,
  );
  const showRemoteBanner = Boolean(
    isRichMode &&
    (hasHtml || effectiveHtml) &&
    hasRemoteImages &&
    !remoteAllowed &&
    !isDanger,
  );
  const unlocking = Boolean(chat.unlockingMailIds[bubble.id]);

  const trState = chat.bubbleTranslations[bubble.id];
  const trActive = Boolean(trState?.visible);
  const bodyTranslation = useMemo<BodyTranslation | undefined>(() => {
    if (!trActive || !trState?.segments) return undefined;
    const clean: Record<string, string> = {};
    for (const [k, v] of Object.entries(trState.segments)) {
      if (typeof v === "string" && v.trim()) clean[k] = v;
    }
    if (Object.keys(clean).length === 0) return undefined;
    return {
      mode: "bilingual",
      segments: clean,
      target: getCurrentLanguage().startsWith("en") ? "en" : "zh-CN",
    };
  }, [trActive, trState]);

  const renderLinkedText = (text: string) =>
    linkifyPlainText(text).map((seg, i) => {
      if (seg.type === "url") {
        return (
          <a
            key={i}
            href={seg.href}
            className="chat-plain-link"
            onClick={(e: MouseEvent<HTMLAnchorElement>) => {
              e.preventDefault();
              e.stopPropagation();
              onExternalLink({ url: seg.href, displayText: seg.text });
            }}
          >
            <span>{seg.text}</span>
            <Icon name="external" size={10} />
          </a>
        );
      }
      if (seg.type === "email") {
        return (
          <a
            key={i}
            href={seg.href}
            className="chat-plain-link"
            onClick={(e: MouseEvent<HTMLAnchorElement>) => {
              e.preventDefault();
              e.stopPropagation();
              onMailto(seg.href);
            }}
          >
            {seg.text}
          </a>
        );
      }
      return <span key={i}>{seg.text}</span>;
    });

  return (
    <>
      {showRemoteBanner && (
        <div className="chat-remote-img-banner">
          <span className="chat-remote-img-hint">
            <Icon name="image" size={13} />
            <span>{t("chat.remoteImagesBlocked")}</span>
          </span>
          <Button
            variant="plain"
            className="chat-remote-img-btn"
            disabled={unlocking}
            onClick={() => void chat.allowBubbleRemoteImages(bubble)}
          >
            {unlocking
              ? t("chat.loadingRemoteImages")
              : t("chat.loadRemoteImagesBtn")}
          </Button>
        </div>
      )}

      {isRichMode && effectiveHtml ? (
        <div className="chat-bubble-html-frame is-primary">
          <SafeMailHtmlView
            html={effectiveHtml}
            theme={workspace.settings.theme}
            htmlThemeMode={workspace.settings.darkHtmlMode ?? "adaptive"}
            onMailto={onMailto}
            onExternalLink={onExternalLink}
            onOpenImage={onOpenImage}
            onRetryInlineCid={onRetryInlineCid}
            translation={bodyTranslation}
          />
        </div>
      ) : isRichMode && hasHtml && loadingHtml ? (
        <div className="chat-bubble-html-loading">
          {t("chat.loadingOriginalHtml")}
        </div>
      ) : paragraphs.length === 0 && hasHtml ? (
        <Button
          variant="plain"
          className="chat-poster-fallback-btn"
          onClick={onOpenOriginal}
        >
          <span>{t("chat.posterFallbackText")}</span>
          <Icon name="external" size={11} />
        </Button>
      ) : (
        <div className="chat-bubble-body">
          {paragraphs.map((p, idx) => {
            const translated = trActive
              ? trState?.segments[p.trim()]
              : undefined;
            return (
              <Fragment key={`${bubble.id}-p-${idx}`}>
                <p>{renderLinkedText(p)}</p>
                {translated && translated !== p.trim() && (
                  <p className="chat-bubble-bilingual-line">{translated}</p>
                )}
              </Fragment>
            );
          })}
        </div>
      )}
    </>
  );
}
