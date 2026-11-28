import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
export default defineConfig({
  plugins: [react()],
  test: {
    include: [
      "spec/**/*.spec.tsx",
      "src/components/onboarding/ConnectSyncDock.test.tsx",
    ],
    environment: "jsdom",
    globals: false,
  },
});
