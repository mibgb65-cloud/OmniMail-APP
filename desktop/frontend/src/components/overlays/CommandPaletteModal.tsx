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
    <DialogOverlay
      style={{ alignItems: "flex-start", paddingTop: 70 }}
      onDismiss={close}
    >
      <DialogContent
        style={{ maxWidth: "min(620px, calc(100vw - 48px))" }}

        aria-label={t("overlays.paletteAria")}
      >
        <div className="compose-row" style={{ padding: "12px 16px" }}>
          <Icon name="command" size={16} />
          <Input
            variant="plain"
            autoFocus
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t("overlays.palettePlaceholder")}
            style={{
              flex: 1,
              border: "none",
              background: "transparent",
              outline: "none",
              color: "var(--text-ink)",
              fontSize: 14,
            }}
          />
          <Kbd>Esc</Kbd>
        </div>

        <div
          className="row"
          style={{
            padding: "8px 16px",
            borderBottom: "1px solid var(--border-default)",
            gap: 6,
          }}
        >
          {CATEGORIES.map(([id, labelKey]) => (
            <Button
              variant={category === id ? "default" : "ghost"}
              size="sm"
              key={id}
              onClick={() => setCategory(id)}
            >
              {t(labelKey)}
            </Button>
          ))}
        </div>

        <FadeScroll
          className="modal-body command-results"
          label={t("overlays.paletteResultsLabel")}
        >
          {commands.map((cmd) => (
            <Button
              variant="plain"
              key={cmd.id}
              className="context-menu-item"
              onClick={cmd.run}
            >
              <span className="row" style={{ gap: 10 }}>
                <Icon name={cmd.icon} size={15} />
                <span>
                  <div style={{ fontWeight: 600 }}>{cmd.title}</div>
                  <div className="text-xs text-muted">{cmd.hint}</div>
                </span>
              </span>
              {cmd.shortcut && <Kbd>{cmd.shortcut}</Kbd>}
            </Button>
          ))}
          {commands.length === 0 && (
            <div
              className="text-muted text-xs"
              style={{ padding: 24, textAlign: "center" }}
            >
              {t("overlays.paletteEmptyHint")}
            </div>
          )}
        </FadeScroll>
      </DialogContent>
    </DialogOverlay>
  );
}
