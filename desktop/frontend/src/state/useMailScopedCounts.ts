import {
  useCallback,
  useMemo,
  useRef,
  useState,
  type Dispatch,
  type MutableRefObject,
  type SetStateAction,
} from "react";
import { countLabelUsage } from "../components/mail/labelPopoverLogic";
import {
  mailApi,
  type MailSearchQuery,
  type ScopedMailCounts,
} from "../services/backendClient";
import type { MailItem } from "../types/mail";
import { isWailsDesktop } from "./storageHelpers";

async function fetchScopedCounts(
  accountId: string,
): Promise<ScopedMailCounts | null> {
  try {
    if (typeof mailApi.getScopedCounts === "function") {
      return await mailApi.getScopedCounts(accountId);
    }
    if (typeof mailApi.getFolderCounts === "function") {
      const folders = await mailApi.getFolderCounts(accountId);
      return { folders, labels: {} };
    }
    return null;
  } catch {
    return null;
  }
}

export function useMailScopedCounts(
  buildQuery: (cursor?: string) => MailSearchQuery,
  accountId: string | null,
  activeQueryRef: MutableRefObject<
    ((cursor?: string) => MailSearchQuery) | null
  >,
  mails: MailItem[],
) {
  const [folderCounts, setFolderCounts] = useState<Record<string, number>>({});
  const [remoteLabelCounts, setRemoteLabelCounts] = useState<
    Record<string, number>
  >({});
  const countSeq = useRef(0);

  // 每次乐观改写标签计数时推进序号，确保早于本次操作的在途刷新返回不会覆写新值
  const setLabelCounts = useCallback<
    Dispatch<SetStateAction<Record<string, number>>>
  >((updater) => {
    countSeq.current++;
    setRemoteLabelCounts(updater);
  }, []);

  const demoLabelCounts = useMemo(() => {
    if (isWailsDesktop()) return null;
    const scoped = accountId
      ? mails.filter((mail) => mail.accountId === accountId)
      : mails;
    return countLabelUsage(scoped);
  }, [accountId, mails]);

  const invalidateCounts = useCallback(() => {
    countSeq.current++;
  }, []);

  const refreshCounts = useCallback(async () => {
    if (activeQueryRef.current !== buildQuery) return;
    const seq = ++countSeq.current;
    const scoped = await fetchScopedCounts(accountId ?? "");
    if (!scoped || seq !== countSeq.current) return;
    setFolderCounts(scoped.folders);
    setRemoteLabelCounts(scoped.labels);
  }, [accountId, activeQueryRef, buildQuery]);

  const resetCounts = useCallback(() => {
    countSeq.current++;
    setFolderCounts({});
    setRemoteLabelCounts({});
  }, []);

  return {
    folderCounts,
    labelCounts: demoLabelCounts ?? remoteLabelCounts,
    setLabelCounts,
    refreshCounts,
    invalidateCounts,
    resetCounts,
  };
}
