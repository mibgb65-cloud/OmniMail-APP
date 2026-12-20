import { useCallback, useRef, useState } from "react";

export function useManualSyncCounter() {
  const [count, setCount] = useState(0);
  const countRef = useRef(0);
  const begin = useCallback(() => {
    countRef.current += 1;
    setCount(countRef.current);
  }, []);
  const end = useCallback(() => {
    countRef.current = Math.max(0, countRef.current - 1);
    setCount(countRef.current);
  }, []);
  const reset = useCallback(() => {
    countRef.current = 0;
    setCount(0);
  }, []);
  const isPending = useCallback(() => countRef.current > 0, []);
  return { pending: count > 0, begin, end, reset, isPending };
}
