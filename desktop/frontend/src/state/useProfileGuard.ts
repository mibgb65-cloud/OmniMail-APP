import { useCallback, useLayoutEffect, useRef } from "react";

// 异步请求可能晚于切换或锁定工作区返回，只允许发起请求的配置继续更新界面。
export function useProfileGuard(profile: string) {
  const current = useRef(profile);
  useLayoutEffect(() => {
    current.current = profile;
    return () => {
      current.current = "";
    };
  }, [profile]);
  return useCallback(() => current.current === profile, [profile]);
}
