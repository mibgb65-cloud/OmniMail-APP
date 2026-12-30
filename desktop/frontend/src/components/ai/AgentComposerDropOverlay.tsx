import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";

export function AgentComposerDropOverlay({ visible }: { visible: boolean }) {
  const { t } = useI18n();
  if (!visible) return null;
  return (
    <div className="agent-drop-overlay" aria-live="polite">
      <Icon name="image" size={18} />
      <span>{t("omni.dropFiles")}</span>
    </div>
  );
}
