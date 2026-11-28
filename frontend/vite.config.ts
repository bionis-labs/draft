import { existsSync, readdirSync, rmSync } from "node:fs";
import { join } from "node:path";
import { defineConfig } from "vite";
import wails from "@wailsio/runtime/plugins/vite";

const outDir = join(import.meta.dirname, "dist");

const keepPlaceholder = {
  name: "keep-placeholder",
  apply: "build" as const,
  buildStart() {
    if (!existsSync(outDir)) return;
    for (const entry of readdirSync(outDir)) {
      if (entry !== ".gitkeep") rmSync(join(outDir, entry), { recursive: true, force: true });
    }
  },
};

export default defineConfig({
  plugins: [keepPlaceholder, wails("./bindings")],
  build: { outDir, emptyOutDir: false },
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
});
