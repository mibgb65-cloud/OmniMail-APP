import { Badge } from "../../ui/badge";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import type { BannerPhase } from "./bannerProgress";

const labels = {
  pending: "translation.liveBadge",
  partial: "translation.partialTranslated",
  failed: "translation.failedBadge",
  complete: "translation.translated",
} as const;
export function TranslationStatusBadge({
  phase,
  soft,
  hard,
}: {
  phase: BannerPhase;
  soft: boolean;
  hard: boolean;
}) {
  const { t } = useI18n();
  const guard = soft ? "soft" : hard ? "hard" : undefined;
  return (
    <Badge
      variant="base"
      className={`translation-badge${guard ? ` is-${guard}` : ""}`}
    >
      {phase === "pending" && !guard ? (
        <i className="translation-pulse" aria-hidden="true" />
      ) : (
        <Icon
          name={
            soft
              ? "shieldWarning"
              : hard
                ? "lock"
                : phase === "complete"
                  ? "check"
                  : "language"
          }
          size={14}
        />
      )}
      {t(
        soft
          ? "translation.privacyGuardBadge"
          : hard
            ? "translation.hardBlockedBadge"
            : labels[phase],
      )}
    </Badge>
  );
}
