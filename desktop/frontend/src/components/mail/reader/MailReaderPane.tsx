import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { mailReaderScrollFlags } from "../../../state/mailListArrivalPolicy";
import type { DarkHtmlMode } from "../../../types/settings";
import {
  ScrollToTopPill,
  scrollViewportToTop,
} from "../../common/ScrollToTopPill";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { useTranslation } from "../translation/TranslationContext";
import { TranslationBanner } from "../translation/TranslationBanner";
import { ReaderCalendarCard } from "./ReaderCalendarCard";
import { QuickReplyBox } from "./QuickReplyBox";
import { ReaderAttachmentsSection } from "./ReaderAttachmentsSection";
import { ReaderSecurityBanners } from "./ReaderSecurityBanners";
import { ReaderEmptyOrSkeleton } from "./ReaderSkeleton";
import { ReaderSubjectSection } from "./ReaderSubjectSection";
import { ReaderThread } from "./ReaderThread";
import { ReaderAi } from "../../ai/reader/ReaderAi";
import { ReaderToolbar } from "./ReaderToolbar";
import { ZoomableReader } from "./zoom/ZoomableReader";

const AT_TOP = { scrolled: false, showReturnTop: false };

export function MailReaderPane() {
  const { t: tr } = useI18n();
  const { workspace, mailStore } = useApp();
  const t = useTranslation();
  const { filteredMails, selectedMail, labels } = mailStore;
  const [layer, setLayer] = useState<HTMLDivElement | null>(null);
  const [summaryProfile, setSummaryProfile] = useState<string>();
  const [htmlModeOverride, setHtmlModeOverride] = useState<{
    mailId: string;
    mode: DarkHtmlMode;
  }>();
  const [scrollState, setScrollState] = useState<{
    scope: string;
    scrolled: boolean;
    showReturnTop: boolean;
  }>();
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const selectedMailId = selectedMail?.id;
  const oldestFirst = workspace.settings.threadOrder === "asc";
  const scrollScope = selectedMailId
    ? `${workspace.activeProfileId}:${selectedMailId}:${oldestFirst}`
    : "";
  const { scrolled, showReturnTop } =
    scrollScope && scrollState?.scope === scrollScope ? scrollState : AT_TOP;
  const defaultHtmlMode: DarkHtmlMode =
    workspace.settings.darkHtmlMode ?? "adaptive";
  const htmlThemeMode: DarkHtmlMode =
    selectedMailId && htmlModeOverride?.mailId === selectedMailId
      ? htmlModeOverride.mode
      : defaultHtmlMode;
  const content = t.result?.content;
  const hasThread = (selectedMail?.messages.length ?? 0) > 1;
  const lastPosition = useRef("");
  useLayoutEffect(() => {
    // 列表摘要先到，会话详情到达后再定位。收起写信返回时保留阅读进度。
    const position = scrollScope + ":" + hasThread;
    if (lastPosition.current === position) return;
    lastPosition.current = position;
    const viewport = scrollRef.current;
    if (!viewport) return;
    viewport.scrollTop = 0;
    if (!hasThread) return;
    const card = viewport.querySelector('.thread-card[aria-current="true"]');
    if (!card) return;
    const top =
      card.getBoundingClientRect().top - viewport.getBoundingClientRect().top;
    if (top > viewport.clientHeight / 2) viewport.scrollTop = top - 16;
  }, [scrollScope, hasThread]);

  if (!selectedMail) {
    return (
      <ReaderEmptyOrSkeleton
        accountCount={workspace.accounts.length}
        accountsHydrated={workspace.accountsHydrated ?? true}
        isInitialLoading={mailStore.isInitialLoading}
      />
    );
  }

  const currentIndex = Math.max(
    0,
    filteredMails.findIndex((m) => m.id === selectedMail.id),
  );
  const navigate = (delta: -1 | 1) => {
    const next = filteredMails[currentIndex + delta];
    if (next) mailStore.openMail(next.id);
  };
  const hasHtmlBody = selectedMail.messages.some((m) => Boolean(m.bodyHtml));
  const showHtmlThemeToggle =
    workspace.settings.theme === "dark" && hasHtmlBody;
  const mailLabels = labels.filter((l) => selectedMail.labels.includes(l.id));
  const translatedSubject =
    t.mode !== "original" ? content?.subject : undefined;

  return (
    <section
      className="panel-card mail-reader-pane"
      aria-label={tr("reader.ariaBodyPane")}
    >
      <ReaderToolbar
        mail={selectedMail}
        currentIndex={currentIndex}
        totalCount={filteredMails.length}
        scrolled={scrolled}
        showHtmlThemeToggle={showHtmlThemeToggle}
        htmlThemeMode={htmlThemeMode}
        onHtmlThemeModeChange={(mode) =>
          setHtmlModeOverride({ mailId: selectedMail.id, mode })
        }
        onNavigate={navigate}
      />
      <TranslationBanner />

      <ZoomableReader className="reader-body" ref={setLayer}>
        <FadeScroll
          className="reader-scroll selectable"
          data-return-pill={showReturnTop}
          label={tr("reader.ariaBodyScroll")}
          viewportProps={{
            ref: scrollRef,
            onScroll: (event) => {
              const el = event.currentTarget;
              const flags =
                el.scrollHeight > el.clientHeight
                  ? mailReaderScrollFlags(el.scrollTop)
                  : AT_TOP;
              setScrollState((prev) =>
                prev?.scope === scrollScope &&
                prev.scrolled === flags.scrolled &&
                prev.showReturnTop === flags.showReturnTop
                  ? prev
                  : { scope: scrollScope, ...flags },
              );
            },
          }}
        >
          <div
            key={workspace.activeProfileId + ":" + selectedMail.id}
            className="reader-motion-stage"
          >
            <ReaderSubjectSection
              mail={selectedMail}
              labels={mailLabels}
              translatedSubject={translatedSubject}
              translationMode={t.mode}
              targetLanguage={content?.target}
            />
            <ReaderSecurityBanners mail={selectedMail} />
            <ReaderAi
              mail={selectedMail}
              layer={layer}
              followSummary={summaryProfile === workspace.activeProfileId}
              onFollowSummary={(v) =>
                setSummaryProfile(v ? workspace.activeProfileId : undefined)
              }
            />
            <ReaderCalendarCard key={selectedMail.id} mail={selectedMail} />
            <ReaderThread
              selectedMail={selectedMail}
              htmlThemeMode={htmlThemeMode}
            />
            <ReaderAttachmentsSection
              attachments={selectedMail.attachments}
              mailSubject={selectedMail.subject}
              bodyHtmlList={selectedMail.messages.map((m) => m.bodyHtml)}
            />
          </div>
        </FadeScroll>

        <ScrollToTopPill
          className="reader-return-top"
          visible={showReturnTop}
          label={tr("common.backToTop")}
          onClick={() => scrollViewportToTop(scrollRef.current)}
        />
      </ZoomableReader>

      <QuickReplyBox mail={selectedMail} />
    </section>
  );
}
