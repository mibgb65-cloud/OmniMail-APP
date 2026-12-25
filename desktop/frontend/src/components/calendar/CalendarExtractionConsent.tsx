import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { AiConsentScope } from "../ai/AiConsentScope";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { PortalModalLayer } from "../common/PortalModalLayer";

export function CalendarExtractionConsent({
  open = true,
  onClose,
  onConfirm,
}: {
  open?: boolean;
  onClose: () => void;
  onConfirm: () => void;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();

  return (
    <PortalModalLayer value={open ? true : null} onClose={onClose}>
      {() => (
        <ModalShell
          heading={t("calendar.extract")}
          subtitle={t("calendar.consentSub")}
          badge={
            <Badge variant="ai">
              <Icon name="omniAi" size={13} />
              <span>{t("calendar.aiSource")}</span>
            </Badge>
          }
          maxWidth={510}
          onClose={onClose}
          footer={
            <>
              <Button
                variant="ghost"
                onClick={() => {
                  onClose();
                  workspace.setOverlay({
                    type: "settings",
                    tab: "ai",
                    aiSection: "sharing",
                  });
                }}
              >
                {t("ai.consentGoSettings")}
              </Button>
              <div className="row">
                <Button variant="secondary" onClick={onClose}>
                  {t("common.cancel")}
                </Button>
                <Button onClick={onConfirm}>
                  <Icon name="sparkle" size={14} />
                  <span>{t("calendar.consentContinue")}</span>
                </Button>
              </div>
            </>
          }
        >
          <AiConsentScope action="calendar" />
          <p className="cal-consent-body">{t("calendar.consent")}</p>
        </ModalShell>
      )}
    </PortalModalLayer>
  );
}
