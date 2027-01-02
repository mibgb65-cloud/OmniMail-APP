import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/ui.css";
import "./styles/corners.css";
import "./styles/tokens.css";
import "./styles/jmap.css";
import "./styles/base.css";
import "./styles/fade-scroll.css";
import "./styles/buttons.css";
import "./styles/controls.css";
import "./styles/switch.css";
import "./styles/groups/workspace.css";
import "./styles/groups/mail.css";
import "./styles/groups/conversation.css";
import "./styles/groups/assistant.css";
import "./styles/groups/overlays.css";
import "./styles/groups/integrations.css";
import "./styles/groups/media.css";
import "./styles/groups/composer.css";
import "./styles/groups/settings.css";
import "./styles/groups/directory.css";
import "./styles/groups/motion.css";
import { t } from "./i18n";
import { detectClientPlatform } from "./utils/platform";
import "./styles/interaction.css";
import "./styles/groups/platform.css";

const root = document.getElementById("root");
if (!root) {
  throw new Error(t("common.missingRoot"));
}

const surface = createRoot(root);
if (
  new URLSearchParams(window.location.search).get("window") ===
  "agent-companion"
) {
  document.documentElement.dataset.window = "agent-companion";
  document.documentElement.dataset.platform = detectClientPlatform();
  void import("./components/ai/collaboration/NativeCompanion").then(
    ({ NativeCompanion }) => {
      surface.render(
        <StrictMode>
          <NativeCompanion />
        </StrictMode>,
      );
    },
  );
} else {
  void import("./App").then(({ default: App }) => {
    surface.render(
      <StrictMode>
        <App />
      </StrictMode>,
    );
  });
}
