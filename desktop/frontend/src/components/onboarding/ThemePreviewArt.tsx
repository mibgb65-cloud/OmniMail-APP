import type { ThemePreference } from "../../types/settings";
import { Icon } from "../common/Icon";

function MiniWindowArt({ variant }: { variant: "light" | "dark" }) {
  return (
    <span className="ob-mini-win" data-theme={variant}>
      <span className="ob-mini-bar">
        <span className="ob-mini-brand" />
        <span className="ob-mini-search" />
      </span>
      <span className="ob-mini-body">
        <span className="ob-mini-sidebar">
          <span className="ob-mini-nav is-active" />
          <span className="ob-mini-nav" />
          <span className="ob-mini-nav is-short" />
        </span>
        <span className="ob-mini-list">
          <span className="ob-mini-mail is-unread">
            <span className="ob-mini-dot" />
            <span className="ob-mini-line" />
          </span>
          <span className="ob-mini-mail">
            <span className="ob-mini-line" />
          </span>
          <span className="ob-mini-mail">
            <span className="ob-mini-line is-short" />
          </span>
        </span>
        <span className="ob-mini-reader">
          <span className="ob-mini-heading" />
          <span className="ob-mini-para" />
          <span className="ob-mini-para is-mid" />
          <span className="ob-mini-para is-short" />
        </span>
      </span>
    </span>
  );
}

export function ThemePreviewArt({
  theme,
  active,
}: {
  theme: ThemePreference;
  active: boolean;
}) {
  return (
    <span className="ob-theme-frame" aria-hidden="true">
      <MiniWindowArt variant={theme === "dark" ? "dark" : "light"} />
      {theme === "system" && (
        <span className="ob-theme-split-dark">
          <MiniWindowArt variant="dark" />
        </span>
      )}
      {active && (
        <span className="ob-theme-check">
          <Icon name="check" size={11} />
        </span>
      )}
    </span>
  );
}
