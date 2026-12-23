/** Attribute that marks an element of a server-drawn page as the mount point of a React island. */
export const IslandAttr = "data-fork-island";

/** Island names, as written in the attribute's value. */
export const Island = { Kit: "kit" } as const;
export type IslandName = (typeof Island)[keyof typeof Island];

/** Values of document.documentElement.dataset.forkUi. */
export const ForkUi = { Ready: "ready" } as const;

/** The kit gallery is shown only when the URL carries this query value. */
export const KIT_QUERY = { Name: "forkkit", On: "1" } as const;

/** The element of assets/obs/fork/shell.html the app mounts into. */
export const APP_ROOT_ID = "fork-app";

/** The page JSON twin (docs/fork-console-api.md); settings pages answer JSON at their own address. */
export const PAGE_API = "/api/fork/v1/page";
export const SETTINGS_PREFIX = "/settings/";
export const JSON_TYPE = "application/json";

/** Upstream's own page, without the app. */
export const CLASSIC_QUERY = { Name: "classic", On: "1" } as const;
/** Asks the server to rebuild a cached summary (upstream's Reload link). */
export const REFRESH_QUERY = { Name: "refresh", On: "1" } as const;

/** Values of a navigation item's Current field (upstream's aria-current). */
export const NavCurrent = { Page: "page", True: "true" } as const;

export const MAIN_ID = "fork-main";

/** The Icon of upstream's Work item (obsNavItem): the sidebar lists go under it. */
export const WORK_ICON = "tasks";

/** Dev mode only: the HMR event Vite sends after scripts/fork-dev.sh restarted the Go server (docs/fork-dev-mode.md). */
export const GO_RESTART_EVENT = "fork:go-restart";
export const APP_NAME = "hivemill obs";

/** The overview screens read their page again this often while the tab is visible and nobody is typing. */
export const REFRESH_MS = 30_000;

/** HM-182: the console's sign-in with users (docs/fork-console-api.md, HM-179). */
export const LOGIN_PATH = "/login";
export const NEXT_QUERY = "next";
export const LOGOUT_PATH = "/settings/logout";
export const REMEMBER_ON = "on";
export const LoginField = { Username: "username", Password: "password", Next: "next", Remember: "remember" } as const;
export const Role = { Admin: "admin", Super: "super_admin" } as const;
export type RoleName = (typeof Role)[keyof typeof Role];

/** The login page's address that comes back to next after sign-in. */
export function loginHref(next: string): string {
  return `${LOGIN_PATH}?${NEXT_QUERY}=${encodeURIComponent(next)}`;
}
