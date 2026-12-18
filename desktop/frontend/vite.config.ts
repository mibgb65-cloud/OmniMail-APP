import { fileURLToPath } from "node:url";
import { readFileSync, readdirSync } from "node:fs";
import tailwindcss from "@tailwindcss/vite";
import { env } from "node:process";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import wails from "@wailsio/runtime/plugins/vite";

const port = Number(env.WAILS_VITE_PORT ?? 9245);
if (!Number.isInteger(port) || port < 1 || port > 65_535) {
  throw new Error("WAILS_VITE_PORT 必须是 1 到 65535 的整数。");
}

export default defineConfig({
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  base: "./",
  build: {
    chunkSizeWarningLimit: 1200,
  },
  server: {
    host: "127.0.0.1",
    port,
    strictPort: true,
  },
  plugins: [
    react(),
    tailwindcss(),
    wails("./bindings"),
    {
      name: "local-pdf-assets",
      apply: "build",
      buildStart() {
        // 本地提供 PDF 字体、中文映射和图像解码资源，保留各自的授权文件。
        for (const dir of ["cmaps", "standard_fonts", "iccs", "wasm"]) {
          const folder = new URL(
            `./node_modules/pdfjs-dist/${dir}/`,
            import.meta.url,
          );
          for (const name of readdirSync(folder)) {
            if (name.startsWith("quickjs-")) continue;
            this.emitFile({
              type: "asset",
              fileName: `pdf-assets/${dir}/${name}`,
              source: readFileSync(new URL(name, folder)),
            });
          }
        }
      },
    },
  ],
});
