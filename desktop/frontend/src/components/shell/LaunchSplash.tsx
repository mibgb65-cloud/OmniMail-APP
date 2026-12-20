import lightLogo from "../../assets/brand/logo.svg?no-inline";
import darkLogo from "../../assets/brand/logo-dark.svg?no-inline";
import { useI18n } from "../../i18n";

interface LaunchSplashProps {
  waiting: boolean;
  exiting: boolean;
  isSlowLoad: boolean;
  statusText: string;
}

function LogoLayer({ part }: { part: "flight" | "tile" }) {
  return (
    <div className={`splash-${part}-layer`}>
      <img className="brand-logo-light" src={`${lightLogo}#${part}`} alt="" />
      <img className="brand-logo-dark" src={`${darkLogo}#${part}`} alt="" />
    </div>
  );
}

export function LaunchSplash({
  waiting,
  exiting,
  isSlowLoad,
  statusText,
}: LaunchSplashProps) {
  const { t } = useI18n();
  return (
    <div
      className="launch-splash"
      data-waiting={waiting}
      data-exiting={exiting}
      role="status"
      aria-live="polite"
      aria-label={t("topbar.splashAria")}
    >
      <div className="splash-center">
        <div className="splash-emblem" aria-hidden="true">
          <LogoLayer part="tile" />
          <div className="flight-path">
            <div className="paper-plane">
              <div className="splash-letter">
                <span className="paper-face paper-blue" />
                <span className="paper-face paper-green" />
                <span className="paper-face paper-yellow" />
                <span className="paper-face paper-red" />
              </div>
              <LogoLayer part="flight" />
            </div>
          </div>
        </div>
        <h1 className="splash-title" lang="en">
          OmniMail
        </h1>
        {isSlowLoad && <span className="splash-status-text">{statusText}</span>}
      </div>
    </div>
  );
}
