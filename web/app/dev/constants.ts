/** Dev mode (docs/fork-dev-mode.md): shared by vite.config.ts and the app. */

/** Environment: where Vite proxies everything outside the app (the Go console). */
export const GO_ORIGIN_ENV = "FORK_DEV_GO";
/** Environment: a file scripts/fork-dev.sh touches when the restarted Go server answers. */
export const RESTART_MARKER_ENV = "FORK_DEV_MARKER";
export const DEFAULT_GO_ORIGIN = "http://127.0.0.1:7461";
export const DEFAULT_DEV_PORT = 5173;
