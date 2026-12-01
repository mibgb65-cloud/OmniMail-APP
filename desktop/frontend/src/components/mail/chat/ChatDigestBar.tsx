import { useI18n } from "../../../i18n";
import type { ChatConversationList, ChatTabId } from "../../../types/chat";
import { Icon } from "../../common/Icon";

export function ChatDigestBar({
  listData,
  activeTab,
  onToggle,
}: {
  listData: ChatConversationList;
  activeTab: ChatTabId;
  onToggle: () => void;
}) {
  const { t } = useI18n();
  if (listData.automatedCount === 0 && activeTab !== "automated") return null;

  const hint =
    activeTab === "automated"
      ? t("chat.digestBackDirect")
      : listData.automatedPreview
        ? t("chat.digestSubtitle", {
            count: listData.automatedCount,
            preview: listData.automatedPreview,
          })
        : t("chat.digestSubtitleEmpty");

  return (
    <button
      type="button"
      className={`chat-digest-bar${activeTab === "automated" ? " is-active" : ""}`}
      onClick={onToggle}
    >
      <Icon name="bell" size={14} />
      <span className="chat-digest-text">
        <strong>{t("chat.digestTitle")}</strong>
        <span className="truncate">{hint}</span>
      </span>
      <Icon name="chevronRight" size={13} />
    </button>
  );
}
