import { Badge } from "../../ui/badge";
import { Button } from "../../ui/button";
import { type CSSProperties, useRef } from "react";
import { useI18n } from "../../../i18n";
import type { EmailAccount, ProviderId } from "../../../types/account";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { Tooltip } from "../../common/Tooltip";
import {
  resolveQuickReplyIdentity,
  useQuickReplyPillLayout,
} from "./useQuickReplyPillLayout";

const titleStyle: CSSProperties = {
  fontSize: 13,
  fontWeight: 600,
  color: "var(--text-ink)",
};

export interface QuickReplyHeaderProps {
  senderName: string;
  account?: EmailAccount;
  fallbackProvider: ProviderId;
  showCollapse: boolean;
  onCollapse: () => void;
}

export function QuickReplyHeader({
  senderName,
  account,
  fallbackProvider,
  showCollapse,
  onCollapse,
}: QuickReplyHeaderProps) {
  const { lang, t } = useI18n();
  const headerRef = useRef<HTMLDivElement | null>(null);
  const measureHostRef = useRef<HTMLDivElement | null>(null);
  const identity = resolveQuickReplyIdentity(account, lang);
  const provider = account?.provider ?? fallbackProvider;
  const providerIcon = <ProviderIcon provider={provider} size={16} />;
  const headerTitle = t("reader.quickReplyOpenHeader", { sender: senderName });

  const stage = useQuickReplyPillLayout(
    headerRef,
    measureHostRef,
    true,
    `${lang}:${headerTitle}:${identity.prefixText}:${identity.coreEmail}:${showCollapse}`,
  );
  const hidePrefix = stage !== "full";

  return (
    <>
      <div ref={headerRef} className="quick-reply-header">
        <span className="quick-reply-header-title">
          <Icon name="reply" size={14} />
          <span className="truncate" style={titleStyle}>
            {headerTitle}
          </span>
        </span>

        <div className="quick-reply-header-right" data-stage={stage}>
          <Tooltip label={identity.tooltipText} placement="top">
            <Badge
              className="quick-reply-lock-pill"
              data-stage={stage}
              aria-label={identity.tooltipText}
            >
              {providerIcon}
              {!hidePrefix && (
                <span className="quick-reply-pill-prefix">
                  {identity.prefixText}
                </span>
              )}
              <span className="quick-reply-pill-email">
                {identity.coreEmail}
              </span>
              <Icon name="lock" size={11} />
            </Badge>
          </Tooltip>

          {showCollapse && (
            <Button
              variant="ghost"
              size="sm"
              data-quick-reply-collapse=""
              style={{ flexShrink: 0 }}
              onClick={onCollapse}
            >
              {t("reader.quickReplyCollapse")}
            </Button>
          )}
        </div>
      </div>

      <div
        ref={measureHostRef}
        className="quick-reply-measure-host"
        aria-hidden="true"
      >
        <span data-measure="title" className="row" style={{ gap: 7 }}>
          <Icon name="reply" size={14} />
          <span style={titleStyle}>{headerTitle}</span>
        </span>
        <Badge data-measure="full" className="quick-reply-lock-pill">
          {providerIcon}
          <span className="quick-reply-pill-prefix">{identity.prefixText}</span>
          <span className="quick-reply-pill-email">{identity.coreEmail}</span>
          <Icon name="lock" size={11} />
        </Badge>
        <Badge data-measure="email" className="quick-reply-lock-pill">
          {providerIcon}
          <span className="quick-reply-pill-email">{identity.coreEmail}</span>
          <Icon name="lock" size={11} />
        </Badge>
      </div>
    </>
  );
}
