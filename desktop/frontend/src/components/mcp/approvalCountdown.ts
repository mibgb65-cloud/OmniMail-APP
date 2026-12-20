export function formatApprovalCountdown(
  expiresAt: number,
  nowMs: number,
): { expired: boolean; clock: string } {
  const diffSec = Math.max(0, Math.floor((expiresAt - nowMs) / 1000));
  if (diffSec <= 0) return { expired: true, clock: "00:00" };
  const mins = String(Math.floor(diffSec / 60)).padStart(2, "0");
  const secs = String(diffSec % 60).padStart(2, "0");
  return { expired: false, clock: `${mins}:${secs}` };
}
