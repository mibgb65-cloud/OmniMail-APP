import logoDarkSvg from "../../assets/brand/logo-dark.svg?no-inline";
import logoSvg from "../../assets/brand/logo.svg?no-inline";
import { useI18n } from "../../i18n";

interface BrandLogoProps {
  size?: number | "100%";
  planeOnly?: boolean;
  showWordmark?: boolean;
}

export function BrandLogo({
  size = 28,
  planeOnly = false,
  showWordmark = true,
}: BrandLogoProps) {
  const { t } = useI18n();
  const fragment = planeOnly ? "#flight" : "";
  return (
    <>
      <span
        className="brand-logo-wrap"
        style={{
          position: "relative",
          width: size,
          height: size,
          display: "inline-block",
          flexShrink: 0,
        }}
      >
        <img
          src={logoSvg + fragment}
          alt={t("common.brandLogoAlt")}
          className="brand-logo-img brand-logo-light"
        />
        <img
          src={logoDarkSvg + fragment}
          alt=""
          aria-hidden="true"
          className="brand-logo-img brand-logo-dark"
        />
      </span>
      {showWordmark && <span className="brand-wordmark">OmniMail</span>}
    </>
  );
}
