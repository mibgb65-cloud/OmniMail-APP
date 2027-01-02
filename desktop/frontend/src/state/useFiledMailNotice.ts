import { Events } from "@wailsio/runtime";
import { useEffect } from "react";
import { useI18n } from "../i18n";
import {
  parseNotificationMailIntent,
  type NotificationMailIntent,
} from "./notificationMailIntent";
import { isWailsDesktop } from "./storageHelpers";
import type { useToasts } from "./useToasts";

function parseFiling(data: unknown) {
  const target = parseNotificationMailIntent(data);
  if (!target) return null;
  const { count, accountTag, folderName } = data as Record<string, unknown>;
  if (
    typeof count !== "number" ||
    !Number.isSafeInteger(count) ||
    count < 1 ||
    typeof accountTag !== "string" ||
    accountTag.length > 130 ||
    typeof folderName !== "string" ||
    !folderName.trim() ||
    folderName.length > 322 ||
    /[\p{Cc}\p{Cf}\p{Zl}\p{Zp}]/u.test(accountTag + folderName)
  )
    return null;
  return {
    target,
    count,
    path: [accountTag, folderName].filter(Boolean).join(" · "),
  };
}

export function useFiledMailNotice(
  profile: string,
  {
    pushToast,
    dismissToast,
  }: Pick<ReturnType<typeof useToasts>, "pushToast" | "dismissToast">,
  openMail: (target: NotificationMailIntent) => void,
) {
  const { t } = useI18n();
  useEffect(() => {
    if (!profile || !isWailsDesktop()) return;
    let active = true;
    let toastId: string | undefined;
    const off = Events.On("omnimail:mail:filed", ({ data }) => {
      const notice = parseFiling(data);
      if (!active || notice?.target.profileId !== profile) return;
      const { target, count, path } = notice;
      if (toastId) dismissToast(toastId);
      toastId = pushToast(
        {
          tone: "info",
          title:
            count === 1
              ? t("folders.filedOne")
              : t("folders.filedMany", { count }),
          detail: count === 1 ? path : t("folders.filedLatest", { path }),
          actionLabel: t(
            count === 1 ? "mailWorkflow.view" : "folders.openLatest",
          ),
          onAction: () => {
            if (active) openMail(target);
          },
        },
        9000,
      );
    });
    return () => {
      active = false;
      off();
      if (toastId) dismissToast(toastId);
    };
  }, [profile, pushToast, dismissToast, openMail, t]);
}
