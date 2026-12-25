import { useEffect, useMemo, useState } from "react";
import { mergePickerPresets, PROVIDER_CATALOG } from "../../data/providers";
import { localizeProviderPreset, useI18n } from "../../i18n";
import { accountApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { ProviderCatalogItem } from "../../types/account";
import { isNonWindowsDesktop } from "../../utils/platform";
import { ModalShell } from "../common/ModalShell";
import {
  adaptPickerPresetsForPlatform,
  countProvidersByCategory,
  filterPickerDirectory,
  resolveProviderTargetOverlay,
  type PickerCategoryFilter,
} from "./addAccountCatalog";
import { AddAccountDirectory } from "./AddAccountDirectory";
import { AddAccountSidebar } from "./AddAccountSidebar";

export function AddAccountModal() {
  const { workspace, updateStore } = useApp();
  const { lang, t } = useI18n();
  const isNonWindows = isNonWindowsDesktop(updateStore.buildInfo.platform);

  const [standardPresets, setStandardPresets] =
    useState<ProviderCatalogItem[]>(PROVIDER_CATALOG);
  const [activeCategory, setActiveCategory] =
    useState<PickerCategoryFilter>("all");
  const [searchQuery, setSearchQuery] = useState("");

  useEffect(() => {
    let alive = true;
    void accountApi
      .listProviderPresets()
      .then((list) => {
        if (alive && list.length > 0) setStandardPresets(list);
      })
      .catch(() => undefined);
    return () => {
      alive = false;
    };
  }, []);

  const localizedPresets = useMemo(
    () =>
      adaptPickerPresetsForPlatform(
        mergePickerPresets(standardPresets).map((item) =>
          localizeProviderPreset(item, lang),
        ),
        isNonWindows,
        t("muse.macWindowsOnlySub"),
      ),
    [isNonWindows, lang, standardPresets, t],
  );

  const counts = useMemo(
    () => countProvidersByCategory(localizedPresets),
    [localizedPresets],
  );

  const directory = useMemo(
    () => filterPickerDirectory(localizedPresets, activeCategory, searchQuery),
    [activeCategory, localizedPresets, searchQuery],
  );

  const handleClose = () => workspace.setOverlay({ type: "none" });
  const handleManualImap = () => workspace.setOverlay({ type: "manual-imap" });

  const headingText = t("onboarding.addAccountHeading");

  return (
    <ModalShell
      maxWidth={980}
      noPadding
      backdropClassName="pcm-backdrop"
      ariaLabel={headingText}
      cardClassName="pcm-modal-card aam-modal-card"
      onClose={handleClose}
    >
      <div className="aam-layout">
        <AddAccountSidebar
          heading={headingText}
          activeCategory={activeCategory}
          counts={counts}
          onSelectCategory={setActiveCategory}
          onOpenManualImap={handleManualImap}
        />

        <AddAccountDirectory
          activeCategory={activeCategory}
          searchQuery={searchQuery}
          directory={directory}
          onSearchChange={setSearchQuery}
          onSelectProvider={(item) =>
            workspace.setOverlay(resolveProviderTargetOverlay(item))
          }
          onSelectOAuthProvider={(provider) =>
            workspace.setOverlay({
              type: "oauth-flow",
              provider,
              stage: "waiting",
            })
          }
          onOpenManualImap={handleManualImap}
          onClose={handleClose}
        />
      </div>
    </ModalShell>
  );
}
