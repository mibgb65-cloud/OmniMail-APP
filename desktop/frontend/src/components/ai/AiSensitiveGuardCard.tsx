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
      <div className="ai-sensitive-head">
        <span className="ai-sensitive-title">
          <Icon name={isHard ? "lock" : "shieldWarning"} size={15} />
          <span>{t(isHard ? "ai.hardBlockTitle" : "ai.softBlockTitle")}</span>
        </span>
        <span className={`ai-sensitive-pill ${isHard ? "is-hard" : "is-soft"}`}>
          {t(isHard ? "ai.hardBlockBadge" : "ai.softBlockBadge")}
        </span>
      </div>

      <div
        className={`ai-sensitive-evidence ${isHard ? "is-hard" : "is-soft"}`}
      >
        <div className="ai-sensitive-evidence-label">
          {t("ai.guardEvidenceLabel")}
        </div>
        <div className="ai-sensitive-evidence-text">{resolvedReason}</div>
      </div>

      <p className="ai-sensitive-desc">
        {t(isHard ? "ai.hardBlockDesc" : "ai.softBlockRedactionNote")}
      </p>

      {isHard ? (
        <div className="ai-sensitive-locked-bar" role="status">
          <Icon name="lock" size={13} />
          <span>{t("ai.hardBlockLockedHint")}</span>
        </div>
      ) : (
        <>
          <button
            type="button"
            className="ai-sensitive-allow-btn"
            disabled={busy}
            onClick={onAllowOnce}
          >
            <Icon name="shield" size={14} />
            <span>{t("ai.softBlockAllowBtn")}</span>
          </button>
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
      <button
        type="button"
        className="ai-override-revoke-btn"
        onClick={onRevoke}
      >
        {t("ai.overrideRevokeBtn")}
      </button>
    </div>
  );
}
