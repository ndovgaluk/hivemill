import { JSON_TYPE, PAGE_API, SETTINGS_PREFIX, type RoleName } from "./constants.ts";

export interface NavItem {
  Label: string;
  Href: string;
  Icon: string;
  Current: string;
}

export interface Crumb {
  Label: string;
  Href: string;
}

export interface RailProject {
  Name: string;
  Open: number;
  Waits: boolean;
}

export interface RailPeer {
  Label: string;
  Href: string;
  Known: boolean;
  Open: number;
  Waits: boolean;
  Age: string;
  Tone: string;
}

export interface RailMachine {
  name: string;
  label: string;
  down: boolean;
  running: number;
  free_slots: number;
  mem_available_mb: number | null;
}

export interface Rail {
  Open: number;
  Needs: number;
  Waits: boolean;
  Projects: RailProject[] | null;
  Peers: RailPeer[] | null;
  Machines: RailMachine[] | null;
  Cap: number;
  Running: number;
}

/** derived.shell: values the server's template methods compute for the shell. */
export interface ShellDerived {
  scope_label: string;
  home: string;
  reload: string;
  waits: string;
  usage_note: string;
}

/** One hidden field of a server form (upstream's hiddenField, no JSON tags). */
export interface HiddenField {
  K: string;
  V: string;
}

export interface FilterPreset {
  label: string;
  href: string;
  current: boolean;
}

/** derived.filters: page.html's filters block as the server computes it (go/internal/hm/fork_derived.go). */
export interface FiltersDerived {
  show: boolean;
  open: boolean;
  summary: string;
  on: boolean;
  action: string;
  hidden: HiddenField[] | null;
  date_filters: boolean;
  ranges: number[] | null;
  days: number;
  presets: FilterPreset[] | null;
  preset_days: string;
  from: string;
  to: string;
  range_err: string;
  range_note: string;
  machines: string[] | null;
  harnesses: string[] | null;
  machine: string;
  harness: string;
  reset: string;
}

/** One sidebar entry (go/internal/hm/fork_nav.go forkNavItem). */
export interface NavListItem {
  id: string;
  title: string;
  status: string;
  label: string;
  tone: string;
  href: string;
  aria: string;
  done?: number;
  total?: number;
  goal?: string;
  current?: boolean;
}

export interface NavListGroup {
  shown: NavListItem[] | null;
  more: number;
  more_label: string;
  more_href: string;
  done: NavListItem[] | null;
  stopped?: NavListItem[] | null;
}

/** nav.alerts: the open owner alerts, counted (go/internal/hm/fork_alerts_view.go). */
export interface NavAlerts {
  open: number;
  worst: string;
}

/** nav.lists: the fork's sidebar goals and tasks (absent on the hub). */
export interface NavLists {
  goals: NavListGroup;
  tasks: NavListGroup;
}

/** One item of a sidebar group (go/internal/hm/fork_nav_groups.go forkNavLink). */
export interface NavGroupLink {
  key: string;
  label: string;
  href: string;
  current?: boolean;
}

/** nav.groups: Work, Insights and System, as main's sidebar (absent on the all-factories scope). */
export interface NavGroup {
  name: string;
  items: NavGroupLink[];
}

export interface Envelope {
  api: number;
  kind: string;
  path: string;
  title: string;
  crumbs: Crumb[] | null;
  now: string;
  tz_offset_min: number;
  signed: boolean;
  /** HM-168: console_sign_in is off, so there is nothing to sign in to (fork_page_json.go). */
  open?: boolean;
  csrf?: string;
  /** HM-179: the signed-in user when users are on. */
  user?: { name: string; role: RoleName; remembered: boolean };
  page: Record<string, unknown>;
  derived: { shell?: ShellDerived; filters?: FiltersDerived } & Record<string, unknown>;
  nav: { primary: NavItem[] | null; section: NavItem[] | null; rail: Rail | null; lists?: NavLists; alerts?: NavAlerts; groups?: NavGroup[]; width?: number; theme?: string };
}

export const FetchError = { Network: "network", NotJson: "not-json", Status: "status" } as const;
export type FetchErrorKind = (typeof FetchError)[keyof typeof FetchError];

export type PageResult =
  | { ok: true; status: number; envelope: Envelope; href: string }
  | { ok: false; error: FetchErrorKind; status: number; message: string };

/** Where the JSON of a page lives: settings pages at their own address (the session cookie's path), others under the twin prefix. */
export function pageJSONAddress(href: string): string {
  return href.startsWith(SETTINGS_PREFIX) ? href : PAGE_API + href;
}

/** The page address a JSON answer came from (after redirects), without the twin prefix. */
function pageHref(url: string, fallback: string): string {
  if (!url) return fallback;
  const u = new URL(url, location.origin);
  const path = u.pathname.startsWith(PAGE_API) ? u.pathname.slice(PAGE_API.length) || "/" : u.pathname;
  return path + u.search;
}

function isEnvelope(v: unknown): v is Envelope {
  return typeof v === "object" && v !== null && typeof (v as Envelope).kind === "string" && "page" in v;
}

/** Loads a page's envelope. A page's own status (404, 409 ...) still comes with its envelope; an answer without one is an error. */
export async function fetchPage(href: string, fetchImpl: typeof fetch = fetch): Promise<PageResult> {
  let res: Response;
  try {
    res = await fetchImpl(pageJSONAddress(href), { headers: { Accept: JSON_TYPE }, credentials: "same-origin" });
  } catch (e) {
    return { ok: false, error: FetchError.Network, status: 0, message: String(e) };
  }
  let body: unknown;
  try {
    body = await res.json();
  } catch {
    return { ok: false, error: FetchError.NotJson, status: res.status, message: `${res.status} ${res.statusText}` };
  }
  if (!isEnvelope(body)) {
    const msg = typeof body === "object" && body !== null && "error" in body ? String((body as { error: unknown }).error) : "";
    return { ok: false, error: FetchError.Status, status: res.status, message: msg || `${res.status}` };
  }
  return { ok: true, status: res.status, envelope: body, href: pageHref(res.url, href) };
}
