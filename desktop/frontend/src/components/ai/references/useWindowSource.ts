import { useCallback, useState } from "react";
import type { ReferenceOption } from "./targets";

interface Source {
  profile: string;
  screen: string;
  item: ReferenceOption;
}

// 详情组件拥有当前选择。离场动画完成时只撤销该组件登记的对象。
export function useWindowSource(
  profile: string,
  screen: string,
  locked: boolean,
) {
  const [source, setSource] = useState<Source>();
  const register = useCallback(
    (view: string, item: ReferenceOption) => {
      if (locked) return;
      const next = { profile, screen: view, item };
      setSource(next);
      return () => setSource((prev) => (prev === next ? undefined : prev));
    },
    [profile, locked],
  );
  const current =
    !locked && source?.profile === profile && source.screen === screen
      ? source.item
      : undefined;
  return { register, current };
}
