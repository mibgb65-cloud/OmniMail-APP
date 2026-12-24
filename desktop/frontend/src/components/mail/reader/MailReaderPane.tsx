import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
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
import { QuickReplyTrigger } from "./QuickReplyTrigger";
import { ReaderAttachmentsSection } from "./ReaderAttachmentsSection";
import { ReaderSecurityBanners } from "./ReaderSecurityBanners";
import { ReaderEmptyOrSkeleton } from "./ReaderSkeleton";
import { ReaderSubjectSection } from "./ReaderSubjectSection";
import { ReaderThread } from "./ReaderThread";
import { ReaderAi } from "../../ai/reader/ReaderAi";
import { ReaderToolbar } from "./ReaderToolbar";
import { useReaderScroll } from "./useReaderScroll";
import { ZoomableReader } from "./zoom/ZoomableReader";

export function MailReaderPane() {
  const { t: tr } = useI18n();
  const { workspace, mailStore, composeStore } = useApp();
  const t = useTranslation();
  const { filteredMails, selectedMail, labels } = mailStore;
  const [footerEnd, setFooterEnd] = useState<HTMLDivElement | null>(null);
  const [layer, setLayer] = useState<HTMLDivElement | null>(null);
  const [summaryProfile, setSummaryProfile] = useState<string>();
  const [quickReplyScope, setQuickReplyScope] = useState("");
  const [htmlModeOverride, setHtmlModeOverride] = useState<{
    mailId: string;
    mode: DarkHtmlMode;
  }>();
  const selectedMailId = selectedMail?.id;
  const oldestFirst = workspace.settings.threadOrder === "asc";
  const scrollScope = selectedMailId
    ? `${workspace.activeProfileId}:${selectedMailId}:${oldestFirst}`
    : "";
  const hasThread = (selectedMail?.messages.length ?? 0) > 1;
  const { scrollRef, scrolled, showReturnTop, onScroll } = useReaderScroll(
    scrollScope,
    hasThread,
  );
  const defaultHtmlMode: DarkHtmlMode =
    workspace.settings.darkHtmlMode ?? "adaptive";
  const htmlThemeMode: DarkHtmlMode =
    selectedMailId && htmlModeOverride?.mailId === selectedMailId
      ? htmlModeOverride.mode
      : defaultHtmlMode;
  const content = t.result?.content;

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
  const mailReplyScope = `${workspace.activeProfileId}:${selectedMail.id}`;
  const quickReplyExpanded = quickReplyScope === mailReplyScope;
  const quickReplyOpen =
    quickReplyExpanded || Boolean(composeStore.quickReplyText.trim());

  return (
    <section
      className="panel-card mail-reader-pane sheet-pane mail-reading-sheet"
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

      <ZoomableReader
        className="reader-body"
        ref={setLayer}
        footerEndRef={setFooterEnd}
        footerStart={
          !quickReplyOpen ? (
            <QuickReplyTrigger
              mail={selectedMail}
              onExpand={() => setQuickReplyScope(mailReplyScope)}
            />
          ) : undefined
        }
      >
        <FadeScroll
          className="reader-scroll selectable"
          data-return-pill={showReturnTop}
          label={tr("reader.ariaBodyScroll")}
          viewportProps={{ ref: scrollRef, onScroll }}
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
              footerEnd={footerEnd}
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

      <QuickReplyBox
        mail={selectedMail}
        expanded={quickReplyExpanded}
        onExpandedChange={(open) =>
          setQuickReplyScope(open ? mailReplyScope : "")
        }
        hideCollapsedTrigger
      />
    </section>
  );
}
