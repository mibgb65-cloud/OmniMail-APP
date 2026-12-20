import { Button } from "../ui/button";
import { useI18n } from "../../i18n/index.ts";
import type { SensitiveBlockTier } from "../../state/sensitiveGuardState.ts";
import { Icon } from "../common/Icon.tsx";

export interface AiSensitiveGuardCardProps {
  tier: SensitiveBlockTier;
  reason?: string;
  busy?: boolean;
  onAllowOnce?: () => void;
}

export function AiSensitiveGuardCard({
  tier,
  reason,
  busy = false,
  onAllowOnce,
}: AiSensitiveGuardCardProps) {
  const { t } = useI18n();
  const isHard = tier === "hard";
  const resolvedReason =
    reason?.trim() ||
    t(isHard ? "ai.hardBlockDefaultReason" : "ai.softBlockDefaultReason");

  return (
    <section
      className={`ai-sensitive-card ${isHard ? "is-hard" : "is-soft"}`}
      data-sensitive-tier={tier}
      aria-label={t(isHard ? "ai.hardBlockTitle" : "ai.softBlockTitle")}
    >
      <div className="ai-sensitive-title">
        <Icon name={isHard ? "lock" : "shieldWarning"} size={15} />
        <span>{t(isHard ? "ai.hardBlockTitle" : "ai.softBlockTitle")}</span>
      </div>

      <div
        className={`ai-sensitive-evidence ${isHard ? "is-hard" : "is-soft"}`}
      >
        <div className="ai-sensitive-evidence-text">{resolvedReason}</div>
      </div>

      {isHard ? (
        <div className="ai-sensitive-locked-bar" role="status">
          <span>{t("ai.hardBlockLockedHint")}</span>
        </div>
      ) : (
        <>
          <p className="ai-sensitive-desc">{t("ai.softBlockRedactionNote")}</p>
          <Button
            variant="plain"
            className="ai-sensitive-allow-btn"
            disabled={busy}
            onClick={onAllowOnce}
          >
            <Icon name="shield" size={14} />
            <span>{t("ai.softBlockAllowBtn")}</span>
          </Button>
          <div className="ai-sensitive-footnote">{t("ai.softBlockFooter")}</div>
        </>
      )}
    </section>
  );
}

export function AiSensitiveOverrideBar({ onRevoke }: { onRevoke: () => void }) {
  const { t } = useI18n();
  return (
    <div className="ai-sensitive-override-bar" role="status">
      <span className="ai-sensitive-override-label">
        <span className="ai-override-dot" aria-hidden="true" />
        <span className="truncate">{t("ai.overrideActiveLabel")}</span>
      </span>
      <Button
        variant="plain"
        className="ai-override-revoke-btn"
        onClick={onRevoke}
      >
        {t("ai.overrideRevokeBtn")}
      </Button>
    </div>
  );
}
