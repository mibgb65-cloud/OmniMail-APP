import { useCallback, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import type { AgentSession } from "../../types/agent";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import {
  computePopoverGeometry,
  usePopoverDismiss,
  type PopoverGeometry,
} from "../common/popoverPosition";

export function AgentSessionPopover({
  sessions,
  activeSessionId,
  onSelectSession,
  onNewSession,
}: {
  sessions: AgentSession[];
  activeSessionId: string;
  onSelectSession: (id: string) => void;
  onNewSession: () => void;
}) {
  const { lang, t } = useI18n();
  const [geo, setGeo] = useState<PopoverGeometry | null>(null);
  const btnRef = useRef<HTMLButtonElement | null>(null);
  const popRef = useRef<HTMLDivElement | null>(null);
  const close = useCallback(() => setGeo(null), []);
  usePopoverDismiss(geo !== null, btnRef, popRef, close);

  const toggle = () => {
    if (geo) {
      close();
      return;
    }
    if (btnRef.current)
      setGeo(computePopoverGeometry(btnRef.current, 268, 280));
  };

  const fmtTime = (ms: number) => {
    if (!ms) return "";
    return new Intl.DateTimeFormat(lang, {
      month: "numeric",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    }).format(ms);
  };

  return (
    <>
      <Tooltip label={t("agentCopilot.historyBtnAria")}>
        <button
          ref={btnRef}
          type="button"
          className={`btn-icon agent-hdr-icon-btn${geo ? " is-active" : ""}`}
          aria-label={t("agentCopilot.historyBtnAria")}
          aria-expanded={geo !== null}
          onClick={toggle}
        >
          <Icon name="clock" size={13} />
        </button>
      </Tooltip>

      {geo &&
        createPortal(
          <div
            ref={popRef}
            role="dialog"
            aria-label={t("agentCopilot.historyBtnAria")}
            className="agent-session-popover"
            style={{
              left: geo.left,
              top: geo.top,
              bottom: geo.bottom,
            }}
          >
            <div className="row-between agent-session-pop-head">
              <strong>{t("agentCopilot.historyBtnAria")}</strong>
              <button
                type="button"
                className="agent-session-new-inline"
                onClick={() => {
                  onNewSession();
                  close();
                }}
              >
                <Icon name="plus" size={11} />
                <span>{t("agentCopilot.newSessionBtn")}</span>
              </button>
            </div>

            <div className="agent-session-list">
              {sessions.length === 0 ? (
                <div className="agent-session-empty">
                  {t("agentCopilot.historyEmpty")}
                </div>
              ) : (
                sessions.slice(0, 12).map((sess) => {
                  const active = sess.id === activeSessionId;
                  return (
                    <button
                      key={sess.id}
                      type="button"
                      className="agent-session-item"
                      data-active={active}
                      onClick={() => {
                        onSelectSession(sess.id);
                        close();
                      }}
                    >
                      <span className="truncate">{sess.title}</span>
                      <small>{fmtTime(sess.updatedAt)}</small>
                    </button>
                  );
                })
              )}
            </div>
          </div>,
          document.body,
        )}
    </>
  );
}
