import { useI18n } from "../../i18n";
import { BrandLogo } from "../common/BrandLogo";

interface LaunchSplashProps {
  waiting: boolean;
  exiting: boolean;
  isSlowLoad: boolean;
  statusText: string;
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
          <div className="flight-path">
            <div className="paper-plane">
              <div className="splash-letter">
                <span className="paper-face paper-blue" />
                <span className="paper-face paper-green" />
                <span className="paper-face paper-yellow" />
                <span className="paper-face paper-red" />
              </div>
              <div className="splash-flight-layer">
                <BrandLogo size="100%" planeOnly showWordmark={false} />
              </div>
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
