import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { getLegalDoc, useI18n } from "../../i18n";
import {
  OFFICIAL_PRIVACY_URL,
  OFFICIAL_TERMS_URL,
} from "../../services/updaterApi";
import { useApp } from "../../state/AppContext";
import { openSafeExternalUrl } from "../../state/desktopActions";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";

export function LegalDocModal({
  doc,
  onAgree,
}: {
  doc: "terms" | "privacy";
  onAgree?: () => void;
}) {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  const data = getLegalDoc(doc, lang);
  const onlineUrl =
    doc === "privacy" ? OFFICIAL_PRIVACY_URL : OFFICIAL_TERMS_URL;

  const close = () => workspace.setOverlay({ type: "none" });
  const switchDoc = (next: "terms" | "privacy") =>
    workspace.setOverlay({ type: "legal-doc", doc: next, onAgree });

  return (
    <ModalShell
      cardClassName="modal-flat-sections"
      heading={`OmniMail ${data.title}`}
      badge={<Badge variant="accent">{data.badge}</Badge>}
      subtitle={data.updatedAt}
      maxWidth={640}
      onClose={close}
      footer={
        <>
          <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
            <div className="settings-choice" role="tablist">
              <Button
                variant="plain"
                role="tab"
                aria-selected={doc === "terms"}
                aria-pressed={doc === "terms"}
                className="settings-choice-item"
                onClick={() => switchDoc("terms")}
              >
                {t("onboarding.legalTermsTab")}
              </Button>
              <Button
                variant="plain"
                role="tab"
                aria-selected={doc === "privacy"}
                aria-pressed={doc === "privacy"}
                className="settings-choice-item"
                onClick={() => switchDoc("privacy")}
              >
                {t("onboarding.legalPrivacyTab")}
              </Button>
            </div>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void openSafeExternalUrl(onlineUrl)}
            >
              <Icon name="external" size={13} />
              <span>{t("onboarding.legalOpenOnlineBtn")}</span>
            </Button>
          </div>
          {onAgree ? (
            <div className="row" style={{ gap: 8 }}>
              <Button variant="secondary" onClick={close}>
                {t("onboarding.legalCloseBtn")}
              </Button>
              <Button
                onClick={() => {
                  onAgree();
                  close();
                }}
              >
                {t("onboarding.legalAgreeBtn")}
              </Button>
            </div>
          ) : (
            <Button onClick={close}>{t("onboarding.legalGotItBtn")}</Button>
          )}
        </>
      }
    >
      <Badge variant="success" style={{ alignSelf: "flex-start" }}>
        <Icon name="shield" size={13} />
        <span>
          {doc === "terms"
            ? t("onboarding.legalTermsPledge")
            : t("onboarding.legalPrivacyPledge")}
        </span>
      </Badge>

      {data.sections.map((sec) => (
        <div key={sec.heading} className="settings-card">
          <strong style={{ fontSize: 14, color: "var(--text-ink)" }}>
            {sec.heading}
          </strong>
          <p
            style={{
              margin: 0,
              fontSize: 13,
              lineHeight: 1.7,
              color: "var(--text-body)",
            }}
          >
            {sec.body}
          </p>
        </div>
      ))}
    </ModalShell>
  );
}
