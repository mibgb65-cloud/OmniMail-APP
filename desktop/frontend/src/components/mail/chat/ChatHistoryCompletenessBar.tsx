import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { chatApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { DownloadProgress } from "../../common/DownloadProgress";
import { Icon } from "../../common/Icon";

export function ChatHistoryCompletenessBar({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { workspace, fullSyncStore, toastStore, mailStore } = useApp();
  const chat = useChatView();
  const { t } = useI18n();
  const [backfilling, setBackfilling] = useState(false);
  const [exhaustedPeers, setExhaustedPeers] = useState<Record<string, boolean>>(
    {},
  );

  const peerKey = detail.conversation.peerKey;
  const candidateAccounts =
    detail.historyAccountIds && detail.historyAccountIds.length > 0
      ? detail.historyAccountIds
      : detail.conversation.accountIds.length > 0
        ? detail.conversation.accountIds
        : detail.defaultAccountId
          ? [detail.defaultAccountId]
          : [];

  const runningStates = candidateAccounts
    .map((id) => fullSyncStore?.byAccount?.get(id))
    .filter((st) => st?.state === "running");

  const isRunning = runningStates.length > 0;
  const shouldShow =
    (Boolean(detail.historyIncomplete) || isRunning) &&
    !exhaustedPeers[peerKey];

  if (!shouldShow) return null;

  const localSum = runningStates.reduce(
    (sum, st) => sum + (st?.localSynced ?? 0),
    0,
  );
  const remoteSum = runningStates.reduce(
    (sum, st) => sum + Math.max(st?.remoteTotal ?? 0, st?.localSynced ?? 0),
    0,
  );

  const handleBackfillContact = async () => {
    if (backfilling) return;
    setBackfilling(true);
    try {
      const scopedAccounts = mailStore.activeAccountId
        ? [mailStore.activeAccountId]
        : candidateAccounts;
      const res = await chatApi.backfillContactHistory(peerKey, scopedAccounts);
      if (res.fetchedCount > 0) {
        toastStore.pushToast({
          tone: "success",
          title: t("fullSync.chatBackfillAddedToast", {
            count: res.fetchedCount,
          }),
        });
        await mailStore.reloadMessages();
        await chat.reloadAllChat();
      } else {
        setExhaustedPeers((prev) => ({ ...prev, [peerKey]: true }));
        toastStore.pushToast({
          tone: "info",
          title: t("fullSync.chatBackfillNoneToast"),
        });
      }
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    } finally {
      setBackfilling(false);
    }
  };

  return (
    <div className="chat-history-completeness-bar">
      <div className="chat-history-completeness-left truncate">
        <Icon
          name={isRunning ? "refresh" : "clock"}
          size={13}
          className={isRunning ? "spin-slow" : undefined}
        />
        <span className="truncate">
          {isRunning && remoteSum > 0
            ? t("fullSync.chatRunningHint", {
                local: localSum,
                remote: remoteSum,
              })
            : t("fullSync.chatIncompleteHint")}
        </span>
      </div>
      {backfilling && (
        <DownloadProgress
          scope="contact"
          accountId={mailStore.activeAccountId}
        />
      )}
      <div className="chat-history-completeness-actions">
        <Button
          variant="plain"
          className="chat-history-backfill-btn"
          disabled={backfilling}
          onClick={() => void handleBackfillContact()}
        >
          {backfilling
            ? t("fullSync.chatBackfillingBtn")
            : t("fullSync.chatBackfillBtn")}
        </Button>
        {!isRunning && (
          <Button
            variant="plain"
            className="chat-history-settings-link"
            onClick={() =>
              workspace.setOverlay({ type: "settings", tab: "sync" })
            }
          >
            {t("fullSync.chatOpenFullSyncBtn")}
          </Button>
        )}
      </div>
    </div>
  );
}
