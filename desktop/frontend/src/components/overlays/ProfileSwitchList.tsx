import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import {
  profileApi,
  parseBackendError,
  type ProfileSummary,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Label } from "../ui/label";
import { Switch } from "../ui/switch";
import { SpaceChoice } from "../shell/SpaceChoice";

export function ProfileSwitchList({
  busy,
  askOnLaunch,
  onSaving,
  onError,
  onSelectSwitch,
  onSelectUnlock,
}: {
  busy: boolean;
  askOnLaunch: boolean;
  onSaving: (busy: boolean) => void;
  onError: (message: string) => void;
  onSelectSwitch: (profile: ProfileSummary) => void;
  onSelectUnlock: (profile: ProfileSummary) => void;
}) {
  const { workspace } = useApp();
  const { t, localizeText } = useI18n();
  const setLaunchChoice = async (checked: boolean) => {
    if (!workspace.activeProfile || busy) return;
    const launchBehavior = checked ? "ask-on-launch" : "last-profile";
    onSaving(true);
    onError("");
    try {
      await profileApi.updateProfile({
        id: workspace.activeProfile.id,
        launchBehavior,
      });
      workspace.setLaunchBehavior(launchBehavior);
    } catch (error) {
      onError(parseBackendError(error).message);
    } finally {
      onSaving(false);
    }
  };
  return (
    <div className="space-manage-list">
      {workspace.profiles.map((profile) => {
        const current = profile.id === workspace.activeProfileId;
        const name = localizeText(profile.name);
        return (
          <div key={profile.id} className="space-manage-row">
            <Button
              variant="plain"
              className="space-option"
              aria-current={current ? "true" : undefined}
              disabled={busy}
              onClick={() => {
                if (profile.locked) onSelectUnlock(profile);
                else if (current) workspace.setOverlay({ type: "none" });
                else onSelectSwitch(profile);
              }}
            >
              <SpaceChoice
                name={name}
                color={profile.color}
                accounts={
                  current ? workspace.accounts.length : profile.accountCount
                }
                current={current}
                locked={profile.locked}
              />
            </Button>
            {!current && (
              <Button
                variant="icon"
                disabled={busy}
                aria-label={t("overlays.profDeleteAria", { name })}
                onClick={() =>
                  workspace.setOverlay({
                    type: "danger-confirm",
                    kind: "delete-profile",
                    targetId: profile.id,
                    targetLabel: name,
                  })
                }
              >
                <Icon name="trash" size={14} />
              </Button>
            )}
          </div>
        );
      })}
      <Label className="settings-row space-launch-choice">
        {t("overlays.profAskOnLaunchLabel")}
        <Switch
          checked={askOnLaunch}
          disabled={busy}
          onCheckedChange={setLaunchChoice}
          aria-label={t("overlays.profAskOnLaunchLabel")}
        />
      </Label>
    </div>
  );
}
