// React Fast Refresh preamble for the console's dev mode (docs/fork-dev-mode.md). Vite's React plugin cannot add it
// to the shell the Go server writes, and the console's policy forbids inline script, so it is a module file. Loaded
// by shell.html only when HIVEMILL_FORK_DEV=1; never part of the built bundle.
import RefreshRuntime from "/@react-refresh";

RefreshRuntime.injectIntoGlobalHook(window);
window.$RefreshReg$ = () => {};
window.$RefreshSig$ = () => (type) => type;
window.__vite_plugin_react_preamble_installed__ = true;
