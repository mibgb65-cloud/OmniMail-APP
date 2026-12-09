import {
  useLayoutEffect,
  useRef,
  type MouseEvent,
  type ReactNode,
} from "react";
import { Icon } from "../../common/Icon";
import {
  translatedSegment,
  animateTranslation,
  type BodyTranslation,
} from "../translation/translatedText";
import { linkifyPlainText } from "./linkifyPlainText";

function PlainTextWithLinks({
  text,
  onExternalLink,
  onMailto,
}: {
  text: string;
  onExternalLink: (payload: { url: string; displayText: string }) => void;
  onMailto: (mailtoUrl: string) => void;
}) {
  const segments = linkifyPlainText(text);
  return (
    <>
      {segments.map((seg, idx) => {
        if (seg.type === "url") {
          return (
            <a
              key={idx}
              href={seg.href}
              className="reader-plain-link"
              onClick={(e: MouseEvent<HTMLAnchorElement>) => {
                e.preventDefault();
                e.stopPropagation();
                onExternalLink({ url: seg.href, displayText: seg.text });
              }}
            >
              <span>{seg.text}</span>
              <Icon
                name="external"
                size={11}
                className="reader-plain-link-icon"
              />
            </a>
          );
        }
        if (seg.type === "email") {
          return (
            <a
              key={idx}
              href={seg.href}
              className="reader-plain-link reader-plain-mailto"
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
        return <span key={idx}>{seg.text}</span>;
      })}
    </>
  );
}

function Paragraph({
  text,
  translation,
  children,
}: {
  text?: string;
  translation?: BodyTranslation;
  children: ReactNode;
}) {
  const ref = useRef<HTMLParagraphElement>(null);
  const previous = useRef(false);
  const wasStreaming = useRef(false);
  useLayoutEffect(() => {
    if (
      ref.current &&
      text &&
      !previous.current &&
      translation?.animateNew &&
      (translation.streaming !== false || wasStreaming.current)
    ) {
      animateTranslation(
        ref.current.querySelector<HTMLElement>(
          ".reader-translated-paragraph",
        ) ?? ref.current,
        translation.mode,
      );
    }
    previous.current = !!text;
    wasStreaming.current = !!translation?.streaming;
  }, [text, translation]);
  return <p ref={ref}>{children}</p>;
}

export function PlainTextBody({
  paragraphs,
  localizeText,
  translation,
  onExternalLink,
  onMailto,
}: {
  paragraphs: string[];
  localizeText: (text: string) => string;
  translation?: BodyTranslation;
  onExternalLink: (payload: { url: string; displayText: string }) => void;
  onMailto: (mailtoUrl: string) => void;
}) {
  return (
    <>
      {paragraphs.map((para, pIdx) => {
        const text =
          translation && translatedSegment(para, translation.segments);
        const displayPara = localizeText(para);
        const mainText =
          translation?.mode === "translated" && text ? text : displayPara;
        return (
          <Paragraph key={pIdx} text={text} translation={translation}>
            <PlainTextWithLinks
              text={mainText}
              onExternalLink={onExternalLink}
              onMailto={onMailto}
            />
            {translation?.mode === "bilingual" && text && (
              <span
                className="reader-translated-paragraph"
                lang={translation.target}
              >
                <PlainTextWithLinks
                  text={text}
                  onExternalLink={onExternalLink}
                  onMailto={onMailto}
                />
              </span>
            )}
          </Paragraph>
        );
      })}
    </>
  );
}
