import { useEffect, type Dispatch, type SetStateAction } from "react";
import { mailApi } from "../services/backendClient";
import type { MailItem } from "../types/mail";
import { isWailsDesktop } from "./storageHelpers";
import { filterMailList } from "./mailFilter";
import { previewMail } from "./mailReadingPolicy";
import { groupPreviewMails } from "./senderGroups";
import type { useNotificationMailSelection } from "./useNotificationMailSelection";
import type { useSenderGroups } from "./useSenderGroups";

export function visibleSelection(
  filter: Parameters<typeof filterMailList>[0],
  notification: ReturnType<typeof useNotificationMailSelection>,
  groups: ReturnType<typeof useSenderGroups>,
  selectedId: string,
) {
  const desktop = isWailsDesktop();
  const filteredMails = desktop
    ? notification.visibleMails
    : groupPreviewMails(filterMailList(filter), groups.enabled, groups.focus);
  const candidates =
    desktop || groups.enabled.length ? filteredMails : filter.mails;
  const selectedMail = notification.pinned
    ? filteredMails[0]
    : previewMail(candidates, filteredMails, selectedId);
  return { filteredMails, selectedMail };
}

export function useMailReaderEffects(
  selectedMail: MailItem | null,
  blockRemoteImages: boolean,
  setMails: Dispatch<SetStateAction<MailItem[]>>,
) {
  const targetId = selectedMail?.id;
  useEffect(() => {
    if (!isWailsDesktop() || !targetId) return;
    let alive = true;
    void mailApi
      .getThreadDetail(targetId)
      .then((detail) => {
        if (!alive || !detail) return;
        setMails((p) =>
          p.map((m) =>
            m.id === targetId
              ? {
                  ...m,
                  ...detail,
                  id: targetId,
                  unread: m.unread,
                  otp: detail.otp ?? m.otp,
                }
              : m,
          ),
        );
      })
      .catch(() => undefined);

    return () => {
      alive = false;
    };
  }, [blockRemoteImages, targetId, setMails]);
}
