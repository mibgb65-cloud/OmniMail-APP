import type { useI18n } from "../../../i18n";

export function localizedEffort(
  id: string,
  t: ReturnType<typeof useI18n>["t"],
) {
  if (id === "max") return t("omni.maximum");
  const known = (
    ["none", "minimal", "low", "medium", "high", "xhigh", "ultra"] as const
  ).find((x) => x === id);
  return known ? t(`codexUi.${known}`) : id;
}
