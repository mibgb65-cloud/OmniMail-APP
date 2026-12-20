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

export function LegalDocModal({ doc }: { doc: "terms" | "privacy" }) {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  const data = getLegalDoc(doc, lang);
  const onlineUrl =
    doc === "privacy" ? OFFICIAL_PRIVACY_URL : OFFICIAL_TERMS_URL;

  return (
    <ModalShell
      heading={`OmniMail ${data.title}`}
      badge={<Badge variant="accent">{data.badge}</Badge>}
      subtitle={data.updatedAt}
      maxWidth={640}
      onClose={() => workspace.setOverlay({ type: "none" })}
      footer={
        <>
          <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
            <Button
              variant={doc === "terms" ? "default" : "secondary"}
              size="sm"
              onClick={() =>
                workspace.setOverlay({ type: "legal-doc", doc: "terms" })
              }
            >
              {t("onboarding.legalTermsTab")}
            </Button>
            <Button
              variant={doc === "privacy" ? "default" : "secondary"}
              size="sm"
              onClick={() =>
                workspace.setOverlay({ type: "legal-doc", doc: "privacy" })
              }
            >
              {t("onboarding.legalPrivacyTab")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void openSafeExternalUrl(onlineUrl)}
            >
              <Icon name="external" size={13} />
              <span>{t("onboarding.legalOpenOnlineBtn")}</span>
            </Button>
          </div>
          <Button onClick={() => workspace.setOverlay({ type: "none" })}>
            {t("onboarding.legalGotItBtn")}
          </Button>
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
