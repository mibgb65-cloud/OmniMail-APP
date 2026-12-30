import { useState } from "react";
import { useApp } from "../../../state/AppContext";
import { agentApi, parseBackendError } from "../../../services/backendClient";
import { useI18n } from "../../../i18n";
import type { AgentOmniUpload } from "../../../types/agent";

export function useOmniUploads() {
  const { agentStore, toastStore } = useApp();
  const { t } = useI18n();
  const [busy, setBusy] = useState(false);
  const addUploads = (items: AgentOmniUpload[]) => {
    const refs = agentStore?.references;
    if (!refs || items.length === 0) return;
    const seen = new Set(
      refs.selected
        .filter((item) => item.kind === "upload")
        .map((item) => item.id),
    );
    let uploads = seen.size;
    let images = refs.selected.filter(
      (item) =>
        item.kind === "upload" && Boolean(item.mimeType?.startsWith("image/")),
    ).length;
    for (const item of items) {
      if (seen.has(item.id)) continue;
      if (uploads >= 8) {
        toastStore.pushToast({
          tone: "warning",
          title: t("omni.uploadLimitFiles"),
        });
        break;
      }
      const image =
        item.isImage || Boolean(item.mimeType?.startsWith("image/"));
      if (image && images >= 4) {
        toastStore.pushToast({
          tone: "warning",
          title: t("omni.uploadLimitImages"),
        });
        continue;
      }
      if (
        refs.add({
          kind: "upload",
          id: item.id,
          label: item.name,
          detail: item.sizeText,
          mimeType: item.mimeType,
        })
      ) {
        seen.add(item.id);
        uploads += 1;
        if (image) images += 1;
      }
    }
  };
  const run = async (load: () => Promise<AgentOmniUpload[]>) => {
    if (busy) return;
    setBusy(true);
    try {
      addUploads(await load());
    } catch (err) {
      toastStore.pushToast({
        tone: "warning",
        title: parseBackendError(err).message || t("omni.uploadFailed"),
      });
    } finally {
      setBusy(false);
    }
  };
  return {
    busy,
    pick: () => run(() => agentApi.pickOmniUploads()),
    pickImages: () => run(() => agentApi.pickOmniImages()),
    stage: (paths: string[]) =>
      paths.length ? run(() => agentApi.stageOmniUploads(paths)) : undefined,
  };
}
