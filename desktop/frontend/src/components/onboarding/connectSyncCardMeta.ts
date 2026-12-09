import type { TranslationKey } from "../../i18n";
import type { AccountConnectTask } from "../../state/useAccountConnectStore";

const STEP_META: ReadonlyArray<{
  shortKey: TranslationKey;
  hintKey: TranslationKey;
}> = [
  {
    shortKey: "onboarding.connectDockStep1Short",
    hintKey: "onboarding.connectDockStep1Hint",
  },
  {
    shortKey: "onboarding.connectDockStep2Short",
    hintKey: "onboarding.connectDockStep2Hint",
  },
  {
    shortKey: "onboarding.connectDockStep3Short",
    hintKey: "onboarding.connectDockStep3Hint",
  },
  {
    shortKey: "onboarding.connectDockStep4Short",
    hintKey: "onboarding.connectDockStep4Hint",
  },
];
const JMAP_SHORT = ["Session", "TLS", "Mail", "SSE"] as const;
const JMAP_HINTS = [
  "jmap.discoveryStep",
  "jmap.authStep",
  "jmap.capabilitiesStep",
  "jmap.pushStep",
] as const;

export function resolveDockCardTexts(
  t: (k: TranslationKey, p?: Record<string, string | number>) => string,
  localizeText: (raw: string) => string,
  task: AccountConnectTask,
  stepIdx: number,
) {
  const stepInfo = STEP_META[stepIdx];
  const isJmap = task.provider === "jmap" || task.provider === "fastmail";
  const isDone = task.phase === "done";
  const isFailed = task.phase === "connect-failed";

  const title =
    task.phase === "testing"
      ? t("onboarding.connectDockTestingTitle", { name: task.accountName })
      : task.phase === "syncing"
        ? task.source === "workbuddy"
          ? t("onboarding.connectDockWorkBuddySyncingTitle")
          : task.source === "muse"
            ? t("onboarding.connectDockMuseSyncingTitle")
            : task.stageText
              ? localizeText(task.stageText)
              : t("onboarding.connectDockSyncingTitle")
        : isDone
          ? t("onboarding.connectDockDoneTitle", { name: task.accountName })
          : isFailed
            ? t("onboarding.connectDockFailedTitle", { name: task.accountName })
            : t("onboarding.connectDockIssueTitle", { name: task.accountName });

  const subline =
    task.phase === "syncing"
      ? task.email
        ? `${task.accountName} · ${task.email}`
        : task.accountName
      : isDone
        ? t("onboarding.connectDockDoneHoverHint")
        : task.email || task.accountName;

  const testingPill =
    task.source === "workbuddy"
      ? t("onboarding.connectDockAgentGatewayPill")
      : task.source === "muse"
        ? t("onboarding.connectDockMuseSessionPill")
        : isJmap
          ? `${stepIdx + 1}/4 ${JMAP_SHORT[stepIdx]}`
          : t(stepInfo.shortKey);

  const failedStepIdx = (task.report?.steps ?? []).findIndex((s) => !s.ok);
  const failedPill =
    failedStepIdx >= 0
      ? t("onboarding.connectDockFailedStageBadge", {
          step: failedStepIdx + 1,
          stage:
            (isJmap ? JMAP_SHORT : ["DNS", "TLS", "IMAP", "SMTP"])[
              failedStepIdx
            ] ?? "",
        })
      : task.source === "oauth" || task.source === "muse"
        ? t("onboarding.connectDockFailedDiagnoseBadge")
        : t("onboarding.connectDockFailedBadge");

  const stepHint =
    task.source === "workbuddy"
      ? t("onboarding.connectDockWorkBuddyTestingHint")
      : task.source === "muse"
        ? t("onboarding.connectDockMuseTestingHint")
        : isJmap
          ? t(JMAP_HINTS[stepIdx])
          : task.source === "oauth" && stepIdx === 2
            ? t("onboarding.connectDockOAuthStep3Hint")
            : task.source === "oauth" && stepIdx === 3
              ? t("onboarding.connectDockOAuthStep4Hint")
              : t(stepInfo.hintKey);

  return { title, subline, testingPill, failedPill, stepHint };
}

export function resolveSyncBodyTexts(
  t: (k: TranslationKey, p?: Record<string, string | number>) => string,
  task: AccountConnectTask,
) {
  const soonHint =
    task.source === "workbuddy"
      ? t("onboarding.connectDockAgentSyncingHint")
      : task.source === "muse"
        ? t("onboarding.connectDockMuseSyncingHint")
        : t("onboarding.connectDockSyncingSoonHint");
  const encLabel =
    task.source === "muse"
      ? t("onboarding.connectDockMuseEncryptedHint")
      : t("onboarding.connectDockEncryptedHint");
  const isDiagSource = task.source === "oauth" || task.source === "muse";
  const savedHint =
    task.source === "oauth" && task.report
      ? t("onboarding.connectDockOAuthFailedSavedHint")
      : isDiagSource || task.source === "workbuddy"
        ? t("onboarding.connectDockAgentFailedSavedHint")
        : t("onboarding.connectDockFailedSavedHint");
  return { soonHint, encLabel, isDiagSource, savedHint };
}
