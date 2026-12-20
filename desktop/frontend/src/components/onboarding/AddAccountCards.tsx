import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import type { ProviderCatalogItem, ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";

function resolveBadgeVariant(tone: ProviderCatalogItem["badgeTone"]) {
  if (tone === "blue") return "accent";
  if (tone === "violet") return "ai";
  if (tone === "amber") return "warning";
  return "default";
}

export function ProviderOptionCard({
  item,
  onSelect,
}: {
  item: ProviderCatalogItem;
  onSelect: (item: ProviderCatalogItem) => void;
}) {
  return (
    <Button
      variant="plain"
      className="aam-provider-card"
      onClick={() => onSelect(item)}
    >
      <div className="aam-card-main">
        <ProviderIcon provider={item.id} size={34} />
        <div className="aam-card-meta">
          <span className="aam-card-name truncate">{item.name}</span>
          <span className="aam-card-sub truncate">{item.subtitle}</span>
        </div>
      </div>
      <Badge
        variant={resolveBadgeVariant(item.badgeTone)}
        className="aam-card-badge"
      >
        {item.badgeText}
      </Badge>
    </Button>
  );
}

export function CustomBalanceCard({ onClick }: { onClick: () => void }) {
  const { t } = useI18n();
  return (
    <Button
      variant="plain"
      className="aam-provider-card is-custom-balance"
      onClick={onClick}
    >
      <div className="aam-card-main">
        <ProviderIcon provider="imap" size={34} />
        <div className="aam-card-meta">
          <span className="aam-card-name truncate">
            {t("onboarding.pickerCustomCardTitle")}
          </span>
          <span className="aam-card-sub truncate">
            {t("onboarding.pickerCustomCardSub")}
          </span>
        </div>
      </div>
      <Badge className="aam-card-badge">
        {t("onboarding.pickerCustomCardBadge")}
      </Badge>
    </Button>
  );
}

export function EnterpriseExtraBanners({
  onSelectOAuth,
  onOpenManualImap,
}: {
  onSelectOAuth: (provider: ProviderId) => void;
  onOpenManualImap: () => void;
}) {
  const { t } = useI18n();
  return (
    <div className="aam-ent-extras">
      <div className="aam-ent-banner">
        <div className="aam-ent-banner-meta">
          <strong className="aam-card-name truncate">
            {t("onboarding.pickerEnterpriseOAuthTitle")}
          </strong>
          <span className="aam-card-sub truncate">
            {t("onboarding.pickerEnterpriseOAuthSub")}
          </span>
        </div>
        <div className="aam-ent-banner-actions">
          <Button
            variant="secondary"
            size="sm"
            onClick={() => onSelectOAuth("outlook")}
          >
            {t("onboarding.pickerEnterpriseM365Btn")}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            onClick={() => onSelectOAuth("gmail")}
          >
            {t("onboarding.pickerEnterpriseGwsBtn")}
          </Button>
        </div>
      </div>

      <div className="aam-ent-banner">
        <div className="aam-card-main">
          <ProviderIcon provider="imap" size={34} />
          <div className="aam-card-meta">
            <strong className="aam-card-name truncate">
              {t("onboarding.pickerEnterpriseManualTitle")}
            </strong>
            <span className="aam-card-sub truncate">
              {t("onboarding.pickerEnterpriseManualSub")}
            </span>
          </div>
        </div>
        <Button variant="secondary" size="sm" onClick={onOpenManualImap}>
          <span>{t("onboarding.pickerEnterpriseManualBtn")}</span>
          <Icon name="arrowRight" size={13} />
        </Button>
      </div>
    </div>
  );
}
