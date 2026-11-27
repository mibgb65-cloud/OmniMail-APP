import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
export default defineConfig({
  plugins: [react()],
  test: {
    include: ["spec/**/*.spec.tsx"],
    environment: "jsdom",
    globals: false,
  },
});
