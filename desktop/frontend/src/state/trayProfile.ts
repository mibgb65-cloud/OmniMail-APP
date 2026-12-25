import { parseBackendError, profileApi } from "../services/backendClient";
import type { DesktopBridgeDeps } from "./desktopBridgeTypes";

export async function switchTrayProfile(
  profileId: string,
  deps: Pick<DesktopBridgeDeps, "setOverlay" | "pushToast">,
) {
  try {
    // 成功后由 ProfileSwitched 统一刷新，托盘菜单里的锁定状态可能已经过期。
    await profileApi.switchProfile(profileId);
  } catch (error) {
    const { code, message } = parseBackendError(error);
    if (code === "ERR_PIN_REQUIRED") {
      deps.setOverlay({
        type: "profile-manage",
        mode: "unlock",
        targetProfileId: profileId,
      });
    } else {
      deps.pushToast({ tone: "danger", title: message });
    }
  }
}
