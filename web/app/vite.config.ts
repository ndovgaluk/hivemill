import { fileURLToPath } from "node:url";

import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import type { Plugin } from "vite";
import { defineConfig } from "vitest/config";

import { DEFAULT_DEV_HOST, DEFAULT_DEV_PORT, DEFAULT_GO_ORIGIN, DEV_HOST_ENV, GO_ORIGIN_ENV, RESTART_MARKER_ENV } from "./dev/constants.ts";
import { toLoopback } from "./dev/origin.ts";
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

const devHost = process.env[DEV_HOST_ENV] || DEFAULT_DEV_HOST;
// Opened to the network (FORK_DEV_HOST): upstream's console accepts only a loopback Host and a same-origin Origin, so
// the proxy hands Go the loopback Host, and Vite's loopback origin only for an Origin or Referer of the dev server
// itself (dev/origin.ts): a foreign one passes unchanged and upstream refuses it. Go itself stays on loopback.
const LOOPBACK_ORIGIN = `http://${DEFAULT_DEV_HOST}:${DEFAULT_DEV_PORT}`;
const ProxyHeader = { Host: "host", Origin: "origin", Referer: "referer" } as const;

// Fixed file names (no hashes): the console's page.html links /assets/obs/fork/app.js and app.css directly.
const FLOW_ENTRY = "/src/flow/App.tsx";
const FLOW_CHUNK = "flow.js";

export default defineConfig({
  plugins: [react(), tailwindcss(), goRestartPlugin(process.env[RESTART_MARKER_ENV])],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  base: BASE,
  server: {
    port: DEFAULT_DEV_PORT,
    strictPort: true,
    host: devHost,
    // changeOrigin false: the Go console sees Vite's Host and Origin, so its loopback and same-origin checks pass
    proxy: {
      [OUTSIDE_BASE]: {
        target: process.env[GO_ORIGIN_ENV] ?? DEFAULT_GO_ORIGIN,
        changeOrigin: false,
        xfwd: true, // HM-180: Go never takes a browser behind the dev server for a loopback program
        configure: (proxy) => {
          if (devHost === DEFAULT_DEV_HOST) return;
          proxy.on("proxyReq", (out, req) => {
            const arrived = req.headers[ProxyHeader.Host];
            out.setHeader(ProxyHeader.Host, new URL(LOOPBACK_ORIGIN).host);
            for (const name of [ProxyHeader.Origin, ProxyHeader.Referer]) {
              const v = req.headers[name];
              const next = toLoopback(typeof v === "string" ? v : undefined, arrived, LOOPBACK_ORIGIN);
              if (next !== undefined) out.setHeader(name, next);
            }
          });
        },
      },
    },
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
        // HM-119: one lazy chunk, the flow debugger (screens/flow/FlowPage.tsx). Named by its entry: rolldown also
        // makes a CSS-only chunk that cssCodeSplit folds into app.css, and a shared fixed name turned ours into flow2.js.
        // Any other lazy chunk gets a hashed name that fork_assets.go does not serve: add it there first.
        chunkFileNames: (c) => (c.facadeModuleId?.endsWith(FLOW_ENTRY) ? FLOW_CHUNK : "chunk-[hash].js"),
      },
    },
  },
  test: {
    environment: "jsdom",
    include: ["src/__tests__/**/*.test.{ts,tsx}"],
    setupFiles: ["src/__tests__/setup.ts"],
  },
});
