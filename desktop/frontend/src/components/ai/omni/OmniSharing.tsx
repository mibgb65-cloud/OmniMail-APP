import { Icon } from "../../common/Icon";
import { Checkbox } from "../../common/Checkbox";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Button } from "../../ui/button";
import type { useComposer } from "../codex/useComposer";

export function OmniSharing({
  composer,
  onDone,
}: {
  onDone: () => void;
  composer: ReturnType<typeof useComposer>;
}) {
  const { agentStore } = useApp();
  const { t } = useI18n();
  const refs = agentStore.references;
  if (!refs || (refs.selected.length && !composer.showHistory)) return null;
  return (
    <div className="omni-sharing" role="group" aria-label={t("collab.source")}>
      {composer.showHistory && (
        <Checkbox
          size="sm"
          ariaLabel={t("omni.include")}
          checked={composer.includeChat}
          onChange={(value) => {
            composer.setIncludeChat(value);
            onDone();
          }}
        >
          {t("omni.include")}
        </Checkbox>
      )}
      {!refs.selected.length && (
        <Button
          variant="plain"
          onClick={() => {
            if (refs.excluded) refs.follow();
            else refs.detach();
            onDone();
          }}
        >
          <Icon name={refs.excluded ? "refresh" : "minus"} size={15} />
          {t(refs.excluded ? "omni.follow" : "omni.detach")}
        </Button>
      )}
    </div>
  );
}
