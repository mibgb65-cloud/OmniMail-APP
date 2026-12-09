import { useCallback, useMemo, useRef, useState } from "react";
import {
  allowSensitiveOnceInState,
  createSensitiveGuardState,
  isMailBlockedForAi,
  recordSensitiveBlockInState,
  revokeSensitiveOverrideInState,
  type GuardCheckMail,
  type SensitiveBlockTier,
  type SensitiveGuardSnapshot,
} from "./sensitiveGuardState";

export function useSensitiveGuard() {
  const [guard, setGuard] = useState<SensitiveGuardSnapshot>(
    createSensitiveGuardState,
  );
  const guardRef = useRef(guard);

  const commit = useCallback(
    (updater: (prev: SensitiveGuardSnapshot) => SensitiveGuardSnapshot) => {
      const next = updater(guardRef.current);
      guardRef.current = next;
      setGuard(next);
      return next;
    },
    [],
  );

  const recordSensitiveBlock = useCallback(
    (mailId: string, tier: SensitiveBlockTier, reason: string) => {
      commit((prev) => recordSensitiveBlockInState(prev, mailId, tier, reason));
    },
    [commit],
  );

  const allowSensitiveOnce = useCallback(
    (mailId: string) => {
      commit((prev) => allowSensitiveOnceInState(prev, mailId));
    },
    [commit],
  );

  const revokeSensitiveOverride = useCallback(
    (mailId: string) => {
      commit((prev) => revokeSensitiveOverrideInState(prev, mailId));
    },
    [commit],
  );

  const resetSensitiveGuard = useCallback(() => {
    const empty = createSensitiveGuardState();
    guardRef.current = empty;
    setGuard(empty);
  }, []);

  const isSensitiveOverridden = useCallback(
    (mailId?: string) =>
      Boolean(mailId && guardRef.current.overriddenSensitiveIds.has(mailId)),
    [],
  );

  const isSensitiveBlocked = useCallback(
    (mail: GuardCheckMail | null | undefined) =>
      isMailBlockedForAi(mail, guardRef.current),
    [],
  );

  const sensitive = useMemo<ReadonlySet<string>>(() => {
    const blocked = new Set<string>();
    for (const [id, info] of Object.entries(guard.sensitiveBlocks)) {
      if (info.tier === "hard" || !guard.overriddenSensitiveIds.has(id)) {
        blocked.add(id);
      }
    }
    return blocked;
  }, [guard]);

  return {
    sensitiveBlocks: guard.sensitiveBlocks,
    overriddenSensitiveIds: guard.overriddenSensitiveIds,
    sensitive,
    recordSensitiveBlock,
    allowSensitiveOnce,
    revokeSensitiveOverride,
    resetSensitiveGuard,
    isSensitiveOverridden,
    isSensitiveBlocked,
  };
}
