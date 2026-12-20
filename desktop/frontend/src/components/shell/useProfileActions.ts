import { useState } from "react";
import { useI18n } from "../../i18n";
import {
  parseBackendError,
  profileApi,
  type ProfileSummary,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";

export function useProfileActions(close: () => void) {
  const { workspace, toastStore } = useApp();
  const { t, localizeText } = useI18n();
  const active = workspace.activeProfile;
  const [busy, setBusy] = useState(false);
  const manage = (
    mode: "switch" | "create" | "unlock",
    targetProfileId?: string,
  ) => {
    close();
    workspace.setOverlay({ type: "profile-manage", mode, targetProfileId });
  };

  const choose = async (profile: ProfileSummary) => {
    if (busy) return;
    if (profile.id === workspace.activeProfileId) {
      close();
      return;
    }
    if (profile.locked) {
      manage("unlock", profile.id);
      return;
    }
    close();
    setBusy(true);
    try {
      const result = await profileApi.switchProfile(profile.id);
      await workspace.refreshProfilesAndAccounts();
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.switchedToProfile", {
          name: localizeText(result.profile.name),
        }),
      });
    } catch (err) {
      const parsed = parseBackendError(err);
      if (parsed.code === "ERR_PIN_REQUIRED") manage("unlock", profile.id);
      else toastStore.pushToast({ tone: "danger", title: parsed.message });
    } finally {
      setBusy(false);
    }
  };
  const lock = async () => {
    if (!active || busy) return;
    close();
    setBusy(true);
    try {
      await profileApi.lockProfile(active.id);
      await workspace.refreshProfilesAndAccounts();
      manage("unlock", active.id);
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t("toasts.lockProfileFailed"),
        detail: parseBackendError(err).message,
      });
    } finally {
      setBusy(false);
    }
  };

  return { busy, choose, manage, lock };
}
