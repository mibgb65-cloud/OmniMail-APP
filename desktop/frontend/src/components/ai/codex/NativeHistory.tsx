import { useEffect, useState } from "react";
import { GetCodexHistory } from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { parseBackendError } from "../../../services/backendClient";
import "./codex-details.css";

type Page = Awaited<ReturnType<typeof GetCodexHistory>>;
export function NativeHistory({ id, back }: { id: string; back: () => void }) {
  const { t } = useI18n();
  const [cursors, setCursors] = useState([""]);
  const [page, setPage] = useState<Page>();
  const [issue, setIssue] = useState("");
  const [refresh, setRefresh] = useState(0);
  useEffect(() => {
    let active = true;
    void GetCodexHistory(id, cursors.at(-1) ?? "")
      .then((data) => {
        if (active) setPage(data);
      })
      .catch((e) => {
        if (active) setIssue(parseBackendError(e).message);
      });
    return () => {
      active = false;
    };
  }, [cursors, id, refresh]);
  const move = (next: string[]) => {
    setIssue("");
    setPage(undefined);
    setCursors(next);
  };
  return (
    <>
      <div className="row-between agent-session-pop-head">
        <strong>{t("codexUi.transcript")}</strong>
        <Button size="sm" variant="ghost" onClick={back}>
          {t("codexUi.back")}
        </Button>
      </div>
      {issue ? (
        <div role="alert" className="codex-history-list">
          {issue}
          <Button
            size="sm"
            variant="ghost"
            onClick={() => {
              setIssue("");
              setRefresh((v) => v + 1);
            }}
          >
            {t("codexUi.retry")}
          </Button>
        </div>
      ) : page ? (
        <>
          <div className="codex-history-list selectable">
            {!page.entries?.length && (
              <span>{t("agentCopilot.historyEmpty")}</span>
            )}
            {page.entries?.map((entry) => (
              <div key={entry.id}>
                <strong>
                  {entry.role === "user" ? t("codexUi.you") : "Codex"}
                </strong>
                <div>{entry.text}</div>
              </div>
            ))}
          </div>
          <div className="row-between">
            <Button
              size="sm"
              variant="ghost"
              disabled={!page.nextCursor || cursors.includes(page.nextCursor)}
              onClick={() => move([...cursors, page.nextCursor])}
            >
              {t("codexUi.earlier")}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              disabled={cursors.length < 2}
              onClick={() => move(cursors.slice(0, -1))}
            >
              {t("codexUi.later")}
            </Button>
          </div>
        </>
      ) : (
        <span role="status">{t("codexUi.processing")}</span>
      )}
    </>
  );
}
