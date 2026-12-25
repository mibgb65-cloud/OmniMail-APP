import { DialogOverlay, DialogContent } from "../ui/dialog";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Kbd } from "../ui/kbd";
import { useCallback, useState } from "react";
import { useI18n, type TranslationKey } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { usePaletteCommands, type PaletteCategory } from "./usePaletteCommands";

const CATEGORIES: Array<readonly [PaletteCategory, TranslationKey]> = [
  ["all", "overlays.paletteCatAll"],
  ["actions", "overlays.paletteCatActions"],
  ["accounts", "overlays.paletteCatAccounts"],
  ["folders", "overlays.paletteCatFolders"],
  ["settings", "overlays.paletteCatSettings"],
];

export function CommandPaletteModal() {
  const { workspace } = useApp();
  const { t } = useI18n();
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState<PaletteCategory>("all");

  const close = useCallback(
    () => workspace.setOverlay({ type: "none" }),
    [workspace],
  );
  const commands = usePaletteCommands(query, category, close);

  return (
    <DialogOverlay className="command-backdrop" onDismiss={close}>
      <DialogContent
        className="command-palette"
        aria-label={t("overlays.paletteAria")}
      >
        <div className="command-query">
          <Icon name="command" size={16} />
          <Input
            variant="plain"
            autoFocus
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t("overlays.palettePlaceholder")}
            aria-label={t("overlays.palettePlaceholder")}
          />
          <Kbd>Esc</Kbd>
        </div>

        <div className="command-filters">
          {CATEGORIES.map(([id, labelKey]) => (
            <Button
              variant="plain"
              aria-pressed={category === id}
              key={id}
              onClick={() => setCategory(id)}
            >
              {t(labelKey)}
            </Button>
          ))}
        </div>

        <FadeScroll
          className="command-results"
          label={t("overlays.paletteResultsLabel")}
        >
          {commands.map((cmd) => (
            <Button
              variant="plain"
              key={cmd.id}
              className="command-result"
              onClick={cmd.run}
            >
              <Icon name={cmd.icon} size={16} />
              <span className="command-result-text">
                <strong className="truncate">{cmd.title}</strong>
                <span className="truncate">{cmd.hint}</span>
              </span>
              {cmd.shortcut && <Kbd>{cmd.shortcut}</Kbd>}
            </Button>
          ))}
          {commands.length === 0 && (
            <div className="command-empty" role="status">
              {t("overlays.paletteEmptyHint")}
            </div>
          )}
        </FadeScroll>
      </DialogContent>
    </DialogOverlay>
  );
}
