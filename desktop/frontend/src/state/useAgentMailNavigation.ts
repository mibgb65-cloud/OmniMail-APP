import { useCallback, useLayoutEffect, useRef } from "react";
import { t } from "../i18n";
import { agentApi, mailApi } from "../services/backendClient";
import type { AgentUINavigateEvent } from "../types/agent";
import type { NotificationMailIntent } from "./notificationMailIntent";
import { openOriginalMailFromChat } from "./openOriginalMailFromChat";
import { isWailsDesktop } from "./storageHelpers";
import type { AgentRuntimeParams } from "./useAgentRuntime";
import { useNotificationRead } from "./useNotificationMailBridge";

type Options = Pick<
  AgentUINavigateEvent,
  "requestId" | "accountId" | "expiresAt"
>;
type Navigation = {
  requestId?: string;
  target: NotificationMailIntent;
  presenting: boolean;
};

function confirm(request: Navigation, opened: boolean) {
  if (request.requestId) {
    void agentApi
      .confirmMailNavigation(request.requestId, request.target, opened)
      .catch(() => undefined);
  }
}

export function useAgentMailNavigation({
  workspace,
  mailStore,
  mailViewMode,
  setMailViewMode,
  toastStore,
  viewport,
  aiStore,
}: AgentRuntimeParams) {
  const { activeProfileId: profileId, activeProfile, overlay } = workspace;
  const unavailable =
    !profileId ||
    activeProfile?.locked ||
    (overlay?.type === "profile-manage" && overlay.mode === "unlock");
  const current = useRef<Navigation | null>(null);
  const markRead = useNotificationRead(
    workspace,
    mailStore.notificationActions,
  );
  const cancelMailNavigation = useCallback(() => {
    if (current.current) confirm(current.current, false);
    current.current = null;
  }, []);
  useLayoutEffect(
    () => cancelMailNavigation,
    [profileId, unavailable, cancelMailNavigation],
  );

  // 用户在加载期间改选邮件或切换列表时，以新的选择为准。
  const selectedId = mailStore.explicitlyOpened
    ? mailStore.selectedMail?.id
    : undefined;
  useLayoutEffect(() => {
    if (current.current && !current.current.presenting) cancelMailNavigation();
  }, [
    workspace.screen,
    mailViewMode,
    mailStore.listScopeKey,
    selectedId,
    cancelMailNavigation,
  ]);

  // 视图与选中邮件已一起提交后再回执，不能把发出加载请求当作已打开。
  useLayoutEffect(() => {
    const request = current.current;
    if (!request?.presenting) return;
    current.current = null;
    const mail = mailStore.selectedMail;
    const opened =
      !unavailable &&
      workspace.screen === "mail" &&
      mailViewMode === "list" &&
      workspace.compactView === "reader" &&
      mail?.id === request.target.mailId &&
      mail.accountId === request.target.accountId;
    confirm(request, opened);
    if (opened && mail?.unread) void markRead(request.target);
  });

  async function openMail(mailId: string, options: Options = {}) {
    const { requestId, accountId, expiresAt } = options;
    const target = { profileId, mailId, accountId: accountId ?? "" };
    const request: Navigation = { requestId, target, presenting: false };
    const expired = () => expiresAt !== undefined && Date.now() >= expiresAt;
    if (unavailable || !mailId || expired()) return confirm(request, false);
    cancelMailNavigation();
    if (!isWailsDesktop()) {
      await openOriginalMailFromChat({
        target: { id: mailId, accountId },
        mailStore,
        setViewMode: setMailViewMode,
        setScreen: workspace.setScreen,
        setCompactView: workspace.setCompactView,
      });
      return;
    }
    current.current = request;
    const detail = await mailApi
      .getThreadDetail(mailId, accountId ? target : undefined)
      .catch(() => null);
    if (current.current !== request) return;
    if (
      expired() ||
      detail?.id !== mailId ||
      !detail.accountId ||
      (accountId && detail.accountId !== accountId)
    ) {
      cancelMailNavigation();
      toastStore.pushToast({
        tone: "warning",
        title: t("omni.openMailFailed"),
      });
      return;
    }
    target.accountId = detail.accountId;
    request.presenting = true;
    mailStore.notificationActions.show(detail);
    workspace.setScreen("mail");
    workspace.setCompactView("reader");
    setMailViewMode("list");
    if (viewport !== "wide") aiStore.setAiOpen(false);
  }

  return { openMail, cancelMailNavigation };
}
