import { useEffect, useRef } from "react";
import { isWailsDesktop } from "./storageHelpers";

const DELTA_THROTTLE_MS = 800;

interface ChatDeltaRefreshParams {
  enabled: boolean;
  mailDeltaTick: number;
  blockRemoteImages?: boolean;
  demoDepsKey: unknown;
  onRefresh: () => void;
  onPolicyRefresh?: () => void;
}

export function useChatDeltaRefresh({
  enabled,
  mailDeltaTick,
  blockRemoteImages,
  demoDepsKey,
  onRefresh,
  onPolicyRefresh,
}: ChatDeltaRefreshParams) {
  const onRefreshRef = useRef(onRefresh);
  const onPolicyRefreshRef = useRef(onPolicyRefresh);
  const lastDeltaTickRef = useRef(mailDeltaTick);
  const lastRunAtRef = useRef(0);
  const timerRef = useRef<number | null>(null);
  const pendingHiddenRef = useRef(false);
  const prevDemoKeyRef = useRef(demoDepsKey);
  const prevBlockRemoteRef = useRef(blockRemoteImages);

  useEffect(() => {
    onRefreshRef.current = onRefresh;
    onPolicyRefreshRef.current = onPolicyRefresh;
  }, [onPolicyRefresh, onRefresh]);

  useEffect(() => {
    if (!enabled) {
      lastDeltaTickRef.current = mailDeltaTick;
      return;
    }
    if (mailDeltaTick === lastDeltaTickRef.current) return;
    lastDeltaTickRef.current = mailDeltaTick;

    if (
      typeof document !== "undefined" &&
      document.visibilityState === "hidden"
    ) {
      pendingHiddenRef.current = true;
      return;
    }

    const trigger = () => {
      timerRef.current = null;
      lastRunAtRef.current = Date.now();
      onRefreshRef.current();
    };
    const elapsed = Date.now() - lastRunAtRef.current;
    if (elapsed >= DELTA_THROTTLE_MS) {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current);
        timerRef.current = null;
      }
      trigger();
    } else if (timerRef.current === null) {
      timerRef.current = window.setTimeout(
        trigger,
        DELTA_THROTTLE_MS - elapsed,
      );
    }
  }, [enabled, mailDeltaTick]);

  useEffect(() => {
    if (typeof document === "undefined") return;
    const onVisibility = () => {
      if (
        document.visibilityState === "visible" &&
        pendingHiddenRef.current &&
        enabled
      ) {
        pendingHiddenRef.current = false;
        lastRunAtRef.current = Date.now();
        onRefreshRef.current();
      }
    };
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, [enabled]);

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current);
        timerRef.current = null;
      }
    };
  }, []);

  // 非桌面演示模式下保留本地内存列表变更响应；桌面模式严禁受 accounts/contacts/mails 触发
  useEffect(() => {
    if (prevDemoKeyRef.current === demoDepsKey) return;
    prevDemoKeyRef.current = demoDepsKey;
    if (!isWailsDesktop() && enabled) {
      onRefreshRef.current();
    }
  }, [demoDepsKey, enabled]);

  // 切换「阻止远程图片」隐私策略时，刷新当前激活会话以同步内联富文本气泡
  useEffect(() => {
    if (prevBlockRemoteRef.current === blockRemoteImages) return;
    prevBlockRemoteRef.current = blockRemoteImages;
    if (enabled) {
      onPolicyRefreshRef.current?.();
    }
  }, [blockRemoteImages, enabled]);
}
