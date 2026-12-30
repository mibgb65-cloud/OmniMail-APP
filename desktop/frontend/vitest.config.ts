import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
export default defineConfig({
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  plugins: [react()],
  test: {
    include: [
      "spec/**/*.spec.tsx",
      "src/components/onboarding/ConnectSyncDock.test.tsx",
      "src/components/onboarding/OAuthStatusColumn.proxy.test.tsx",
      "src/components/onboarding/ProviderGuideForm.jmap.test.tsx",
      "src/components/shell/SyncStatusPopover.jmap.test.tsx",
      "src/components/mcp/McpSendApprovalDock.test.tsx",
      "src/components/settings/mcp/McpKeyModal.test.tsx",
      "src/components/settings/NetworkProxyCard.test.tsx",
      "src/components/settings/ai/OtpExtractCard.test.tsx",
      "src/components/settings/AiSettingsTab.agent.test.tsx",
      "src/components/ai/AgentCopilotPane.test.tsx",
      "src/components/ai/AgentUploadImageThumbs.test.tsx",
      "src/components/ai/AgentTurnAttachments.test.tsx",
      "src/components/ai/useAgentComposerDrop.test.tsx",
      "src/components/ai/omni/OmniUploadButton.test.tsx",
      "src/state/useAgentUiBridge.test.tsx",
      "src/components/common/OtpFloatingCard.test.tsx",
      "src/components/compose/ComposeRichEditor.test.tsx",
      "src/components/mail/chat/ChatWorkspaceView.test.tsx",
      "src/components/mail/chat/ChatPhase2Polish.test.tsx",
      "src/components/mail/chat/ChatRealWorldFeed.test.tsx",
      "src/utils/fullSyncDisplay.spec.ts",
    ],
    environment: "jsdom",
    globals: false,
  },
});
