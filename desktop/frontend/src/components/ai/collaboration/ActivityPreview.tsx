import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { activityIcon, activityLabel, stepStatus } from "./activity";
import type { CompanionStep } from "../../../../bindings/omnimail/models";
import type { CompanionProps } from "./companionFrame";

function PreviewText({ text }: { text: string }) {
  const rows = text.split(/\r?\n/);
  if (!rows.some((row) => row.includes("\t"))) return <>{text}</>;
  const cells = rows.map((row) => row.split("\t"));
  const columns = Math.max(...cells.map((row) => row.length));
  return (
    <table>
      <tbody>
        {cells.map((row, index) => (
          <tr key={index}>
            {row.length === 1 ? (
              <td colSpan={columns}>{row[0]}</td>
            ) : (
              row.map((value, col) => <td key={col}>{value}</td>)
            )}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function PreviewImage({ step }: { step: CompanionStep }) {
  const { t } = useI18n();
  const [failed, setFailed] = useState(false);
  if (
    !step.image ||
    !/^(?:data:image\/(?:jpeg|png);base64,|\/omnimail-attachment\/)/.test(
      step.image,
    )
  )
    return null;
  return failed ? (
    <small>{t("collab.fileError")}</small>
  ) : (
    <img
      src={step.image}
      alt={step.title || t("collab.image")}
      onError={() => setFailed(true)}
    />
  );
}

function ReplyPreview({
  message,
  running,
}: {
  message: string;
  running: boolean;
}) {
  const viewport = useRef<HTMLParagraphElement>(null);
  const follow = useRef(true);
  useLayoutEffect(() => {
    const el = viewport.current;
    if (!el || !follow.current) return;
    // 长回复完成后预览由最新片段切回开头。
    el.scrollTop = running ? el.scrollHeight : 0;
  }, [message, running]);
  return (
    <p
      className="companion-empty"
      ref={viewport}
      tabIndex={0}
      onScroll={({ currentTarget: el }) => {
        follow.current = el.scrollHeight - el.scrollTop - el.clientHeight <= 24;
      }}
    >
      {message.replace(/^#{1,6}\s+/gm, "").replace(/\*\*/g, "")}
    </p>
  );
}

export function ActivityPreview({ view, act }: CompanionProps) {
  const { t } = useI18n();
  const steps = view.steps ?? [];
  const step = steps.find((item) => item.callId === view.currentId);
  const pinned = view.currentId !== view.latestId;
  const failed = view.state === "failed";
  const message = view.message;
  if (!step && !message) return null;
  return (
    <div className="companion-body">
      {step ? (
        <section
          className="companion-preview"
          key={step.callId}
          aria-label={t("collab.preview")}
        >
          <div className="companion-source">
            <Icon name={activityIcon(step)} size={17} />
            <strong title={step.title} className="truncate">
              {step.title || activityLabel(step)}
            </strong>
          </div>
          <div className="companion-caption" data-error={!!step.errorCode}>
            {step.title && <span>{activityLabel(step)}</span>}
            <span>{stepStatus(step)}</span>
          </div>
          {step.preview && (
            <div className="companion-excerpt" tabIndex={0}>
              <PreviewText text={step.preview} />
            </div>
          )}
          {step.errorCode && (
            <div className="companion-error">{step.errorCode}</div>
          )}
          <PreviewImage step={step} />
        </section>
      ) : (
        <ReplyPreview
          key={view.turnId}
          message={message ?? ""}
          running={view.state === "running"}
        />
      )}
      {step && failed && <p className="companion-error">{message}</p>}
      {(steps.length > 1 || (steps.length > 0 && !view.latestId)) && (
        <>
          <div className="companion-history-title">
            <span>
              {t("collab.history")} · {steps.length}
            </span>
            {pinned && (
              <Button variant="plain" onClick={() => act("pin", "")}>
                {t(view.latestId ? "collab.live" : "collab.backToResult")}
              </Button>
            )}
          </div>
          <div className="companion-history">
            {[...steps].reverse().map((item) => (
              <Button
                variant="plain"
                key={item.callId}
                aria-pressed={item.callId === step?.callId}
                onClick={() => act("pin", item.callId)}
              >
                <Icon
                  name={
                    item.errorCode
                      ? "alertCircle"
                      : item.status === "running"
                        ? "clock"
                        : activityIcon(item)
                  }
                  size={14}
                />
                <span className="truncate" title={item.title}>
                  {item.title || activityLabel(item)}
                </span>
                <small>{stepStatus(item)}</small>
              </Button>
            ))}
          </div>
        </>
      )}
    </div>
  );
}
