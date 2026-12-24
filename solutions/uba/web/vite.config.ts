import { fileURLToPath, URL } from "node:url";

import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The dashboard renders the registry sources from the repository root, so the
// dev server has to read outside its own root.
const repoRoot = fileURLToPath(new URL("../../..", import.meta.url));

export default defineConfig({
  root: fileURLToPath(new URL(".", import.meta.url)),
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: [
      // ui-lib owns `cn`; the dashboard consumes it instead of keeping a copy.
      {
        find: /^@\/lib\/utils$/,
        replacement: fileURLToPath(new URL("../../../ui/ui-lib/registry/lib/utils.ts", import.meta.url)),
      },
      { find: "@ui", replacement: fileURLToPath(new URL("../../../ui/ui-lib/registry", import.meta.url)) },
      { find: "@", replacement: fileURLToPath(new URL("./src", import.meta.url)) },
    ],
  },
  server: {
    host: "127.0.0.1",
    port: 5175,
    strictPort: true,
    fs: {
      allow: [repoRoot],
    },
    // Dev runs against the Go server; the built site is served by that same
    // server through server-sdk/ui, so no proxy is needed in production.
    proxy: {
      "/api": {
        target: "http://127.0.0.1:8090",
        changeOrigin: false,
      },
    },
  },
  preview: {
    host: "127.0.0.1",
    port: 4175,
    strictPort: true,
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
    sourcemap: true,
  },
});
