import { useEffect, useState } from "react";
import { aiApi } from "../../../services/backendClient";

export function useProviderKeyMask(
  provider: string,
  baseUrl: string,
  fallback: string,
) {
  const [keyRevision, setKeyRevision] = useState(0);
  const [keyState, setKeyState] = useState<{ baseUrl: string; mask: string }>();

  useEffect(() => {
    let active = true;
    const timer = window.setTimeout(() => {
      void aiApi
        .getApiKeyMask(provider, baseUrl)
        .then((mask) => {
          if (active) setKeyState({ baseUrl, mask });
        })
        .catch(() => {
          if (active) setKeyState({ baseUrl, mask: "" });
        });
    }, 180);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [provider, baseUrl, keyRevision]);

  function refreshMask() {
    setKeyState(undefined);
    setKeyRevision((revision) => revision + 1);
  }
  return {
    keyMask: keyState?.baseUrl === baseUrl ? keyState.mask : fallback,
    refreshMask,
  };
}
