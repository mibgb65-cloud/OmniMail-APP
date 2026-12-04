import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";

export function CalendarJoinActions({
  link,
  primary,
  onError,
}: {
  link: string;
  primary?: boolean;
  onError: (error: unknown) => void;
}) {
  const { t } = useI18n();
  const { workspace, toastStore } = useApp();
  if (!/^https?:\/\//i.test(link)) return null;
  const copy = async () => {
    await navigator.clipboard.writeText(link);
    toastStore.pushToast({
      tone: "success",
      title: t("toasts.copiedMeetingLink"),
    });
  };
  return (
    <>
      <button
        type="button"
        className={`btn btn-sm ${primary ? "btn-primary" : "btn-secondary"}`}
        onClick={() =>
          workspace.setOverlay({ type: "external-link", url: link })
        }
      >
        <Icon name="video" size={13} /> {t("calendar.join")}
      </button>
      <button
        type="button"
        className="btn btn-secondary btn-sm"
        onClick={() => {
          void copy().catch(onError);
        }}
      >
        {t("reader.icsCopyLink")}
      </button>
    </>
  );
}
