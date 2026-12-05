import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";
import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { brotliCompressSync, constants, gzipSync } from "node:zlib";

const compressForServer = process.env.KARY_SERVER_BUILD === "true" && process.env.PRODUCTION === "true";

function serverAssetCompression() {
  return {
    name: "kary-server-asset-compression",
    apply: "build" as const,
    closeBundle() {
      const root = resolve(process.cwd(), "dist");
      const compressible = /\.(?:css|html|js|json|svg|txt|xml|wasm)$/i;
      const visit = (dir: string) => {
        for (const entry of readdirSync(dir, { withFileTypes: true })) {
          const file = resolve(dir, entry.name);
          if (entry.isDirectory()) {
            visit(file);
            continue;
          }
          if (!compressible.test(entry.name)) continue;
          const input = readFileSync(file);
          if (input.length < 256) continue;

          const brotli = brotliCompressSync(input, {
            params: { [constants.BROTLI_PARAM_QUALITY]: 11 },
          });
          if (brotli.length + 32 < input.length) writeFileSync(`${file}.br`, brotli);

          const gzip = gzipSync(input, { level: 9 });
          if (gzip.length + 32 < input.length) writeFileSync(`${file}.gz`, gzip);
        }
      };
      visit(root);
    },
  };
}

function buildModeMarker() {
  return {
    name: "kary-build-mode-marker",
    apply: "build" as const,
    closeBundle() {
      const cacheDir = resolve(process.cwd(), "node_modules/.cache");
      mkdirSync(cacheDir, { recursive: true });
      const marker = compressForServer ? "kary-server-assets" : "kary-desktop-assets";
      const otherMarker = compressForServer ? "kary-desktop-assets" : "kary-server-assets";
      rmSync(resolve(cacheDir, otherMarker), { force: true });
      writeFileSync(resolve(cacheDir, marker), "built");
    },
  };
}

// https://vitejs.dev/config/
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [vue(), tailwindcss(), wails("./bindings"), ...(compressForServer ? [serverAssetCompression()] : []), buildModeMarker()],
});
