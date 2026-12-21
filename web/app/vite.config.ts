import { fileURLToPath } from "node:url";

import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import type { Plugin } from "vite";
import { defineConfig } from "vitest/config";

import { DEFAULT_DEV_PORT, DEFAULT_GO_ORIGIN, GO_ORIGIN_ENV, RESTART_MARKER_ENV } from "./dev/constants.ts";
import { GO_RESTART_EVENT } from "./src/constants.ts";

const BASE = "/assets/obs/fork/";
// Dev mode: everything outside the app's base goes to the Go console, so pages, JSON, cookies and forms share one origin.
const OUTSIDE_BASE = `^/(?!${BASE.slice(1)}).*`;

/** Dev mode: tells the page the Go server is back (scripts/fork-dev.sh touches the marker), so it refetches its JSON. */
function goRestartPlugin(marker: string | undefined): Plugin {
  return {
    name: "fork-go-restart",
    apply: "serve",
    configureServer(server) {
      if (!marker) return;
      server.watcher.add(marker);
      const notify = (file: string) => {
        if (file === marker) server.ws.send({ type: "custom", event: GO_RESTART_EVENT });
      };
      server.watcher.on("change", notify);
      server.watcher.on("add", notify);
    },
  };
}

// Fixed file names (no hashes): the console's page.html links /assets/obs/fork/app.js and app.css directly.
export default defineConfig({
  plugins: [react(), tailwindcss(), goRestartPlugin(process.env[RESTART_MARKER_ENV])],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  base: BASE,
  server: {
    port: DEFAULT_DEV_PORT,
    strictPort: true,
    host: "127.0.0.1",
    // changeOrigin false: the Go console sees Vite's Host and Origin, so its loopback and same-origin checks pass
    proxy: { [OUTSIDE_BASE]: { target: process.env[GO_ORIGIN_ENV] ?? DEFAULT_GO_ORIGIN, changeOrigin: false } },
  },
  build: {
    outDir: "../../go/internal/hm/assets/obs/fork",
    // false: the folder also holds the Go-owned shell.html (go/internal/hm/fork_shell.go); the bundle names are fixed
    emptyOutDir: false,
    cssCodeSplit: false,
    rollupOptions: {
      input: "src/main.tsx",
      output: {
        entryFileNames: "app.js",
        assetFileNames: "app[extname]",
        codeSplitting: false,
      },
    },
  },
  test: {
    environment: "jsdom",
    include: ["src/__tests__/**/*.test.{ts,tsx}"],
    setupFiles: ["src/__tests__/setup.ts"],
  },
});
