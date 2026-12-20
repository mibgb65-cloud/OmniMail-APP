import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError, profileApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { PasswordInput } from "../common/PasswordInput";
import {
  ProfileCreateForm,
  type CreateProfileFormValues,
} from "./ProfileCreateForm";
import { ProfileSwitchList } from "./ProfileSwitchList";

export function ProfileManageModal({
  initialMode = "switch",
  targetProfileId,
}: {
  initialMode?: "switch" | "create" | "unlock";
  targetProfileId?: string;
}) {
  const { workspace, desktopBridge, toastStore } = useApp();
  const { t, localizeText } = useI18n();
  const [mode, setMode] = useState<"switch" | "create" | "unlock">(initialMode);
  const [unlockTargetId, setUnlockTargetId] = useState(
    targetProfileId || workspace.activeProfileId,
  );
  const [pinInput, setPinInput] = useState("");
  const [errorMsg, setErrorMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const askOnLaunch = workspace.launchBehavior === "ask-on-launch";
  const [form, setForm] = useState<CreateProfileFormValues>({
    name: "",
    pin: "",
    customDir: "",
  });
  const mustUnlock = Boolean(
    workspace.activeProfile?.locked && mode === "unlock",
  );
  const closeModal = () =>
    !busy && !mustUnlock && workspace.setOverlay({ type: "none" });
  const finishWithToast = async (
    name: string,
    key: "toasts.switchedToProfile" | "toasts.createdProfile",
  ) => {
    await workspace.refreshProfilesAndAccounts();
    workspace.setOverlay({ type: "none" });
    toastStore.pushToast({
      tone: "success",
      title: t(key, { name: localizeText(name) }),
    });
  };

  const doSwitch = async (id: string, pin = "") => {
    setBusy(true);
    setErrorMsg("");
    try {
      const res = await profileApi.switchProfile(id, pin);
      setPinInput("");
      await finishWithToast(res.profile.name, "toasts.switchedToProfile");
    } catch (err) {
      const parsed = parseBackendError(err);
      if (parsed.code === "ERR_PIN_REQUIRED") {
        setUnlockTargetId(id);
        setMode("unlock");
      } else setErrorMsg(parsed.message);
    } finally {
      setBusy(false);
    }
  };

  const doCreate = async () => {
    if (!form.name.trim() || busy) return;
    setBusy(true);
    setErrorMsg("");
    try {
      const created = await profileApi.createProfile({
        name: form.name.trim(),
        badge: Array.from(form.name.trim())[0],
        color: "#2563EB",
        customDir: form.customDir.trim() || undefined,
        themePreference: workspace.settings.themePreference,
        pin: form.pin.trim() || undefined,
      });
      await profileApi.switchProfile(created.id, form.pin.trim());
      await finishWithToast(created.name, "toasts.createdProfile");
    } catch (err) {
      setErrorMsg(parseBackendError(err).message);
    } finally {
      setBusy(false);
    }
  };

  const onPrimary = () => {
    if (mode === "create") void doCreate();
    else if (mode === "unlock") void doSwitch(unlockTargetId, pinInput);
    else {
      setErrorMsg("");
      setMode("create");
    }
  };
  const pinLength = Array.from(form.pin.trim()).length;
  const primaryDisabled =
    busy ||
    (mode === "create" &&
      (!form.name.trim() || (pinLength > 0 && pinLength < 4))) ||
    (mode === "unlock" && pinInput.trim().length < 4);
  const heading =
    mode === "unlock"
      ? t("overlays.profUnlockHeading")
      : mode === "create"
        ? t("overlays.profCreateHeading")
        : t("overlays.profManageHeading");
  const primaryText =
    mode === "create"
      ? t("overlays.profCreateAndSwitchBtn")
      : mode === "unlock"
        ? t("overlays.profUnlockEnterBtn")
        : t("overlays.profNewWorkspaceBtn");
  const rawTargetName =
    workspace.profiles.find((p) => p.id === unlockTargetId)?.name ??
    unlockTargetId;
  return (
    <ModalShell
      heading={heading}
      maxWidth={408}
      cardClassName={mode === "switch" ? "space-manage-modal" : undefined}
      onClose={closeModal}
      footer={
        <>
          {!mustUnlock && mode !== "switch" && (
            <Button
              variant="ghost"
              disabled={busy}
              onClick={() => {
                setPinInput("");
                setErrorMsg("");
                setMode("switch");
              }}
            >
              {t("overlays.profBackToListBtn")}
            </Button>
          )}
          <Button disabled={primaryDisabled} onClick={onPrimary}>
            {mode === "switch" && <Icon name="plus" size={14} />}
            {primaryText}
          </Button>
        </>
      }
    >
      {errorMsg && (
        <Badge variant="destructive" style={{ alignSelf: "flex-start" }}>
          {errorMsg}
        </Badge>
      )}
      {mode === "unlock" && (
        <div className="settings-card" style={{ gap: 10 }}>
          <div style={{ fontSize: 13, fontWeight: 700 }}>
            {t("overlays.profTargetLabel", {
              name: localizeText(rawTargetName),
            })}
          </div>
          <PasswordInput
            value={pinInput}
            onChange={setPinInput}
            placeholder={t("overlays.profPinPlaceholder")}
            ariaLabel={t("overlays.profPinAria")}
          />
        </div>
      )}
      {mode === "create" && (
        <ProfileCreateForm
          val={form}
          onChange={(patch) => setForm((prev) => ({ ...prev, ...patch }))}
          onPickDir={() =>
            void desktopBridge.pickDirectory().then((d) => {
              if (d) setForm((f) => ({ ...f, customDir: d }));
            })
          }
        />
      )}
      {mode === "switch" && (
        <ProfileSwitchList
          busy={busy}
          askOnLaunch={askOnLaunch}
          onError={setErrorMsg}
          onSaving={setBusy}
          onSelectSwitch={(p) => void doSwitch(p.id)}
          onSelectUnlock={(p) => {
            setUnlockTargetId(p.id);
            setMode("unlock");
          }}
        />
      )}
    </ModalShell>
  );
}
