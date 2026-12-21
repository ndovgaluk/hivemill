/**
 * Links for controls React owns (tabs, sort, paging, filters), keeping the keys upstream's link helpers keep
 * (go/internal/hm/obs_http.go: Q, ResetQ, ThemeQ; obs_range.go: PresetQ; obs_quality.go: insightKeys). A screen uses
 * the server's own Href when the model has one.
 */

export const Key = {
  Machine: "machine",
  Harness: "harness",
  From: "from",
  To: "to",
  Days: "days",
  Project: "project",
  Theme: "theme",
} as const;

/** insightKeys (obs_quality.go). */
export const INSIGHT_KEYS = ["goal", "group", "sort", "dir"] as const;
/** Q (obs_http.go): the filters every link keeps, in this order of reading. */
export const Q_KEYS = [Key.Machine, Key.Harness, Key.From, Key.To, Key.Days, Key.Project, Key.Theme] as const;
/** ResetQ (obs_http.go): what Reset keeps; it drops the filters. */
export const RESET_KEYS = ["project", "theme", "p", "g", "k", "s", "by", "tab", "status", "q", "show", "view", "stage", "step", "offset", ...INSIGHT_KEYS] as const;
/** ThemeQ (obs_http.go): the selection a theme switch keeps, on top of Q. */
export const THEME_KEYS = ["p", "g", "k", "s", "by", "t", "tab", "status", "q", "show", "limit", "view", "stage", "step", "offset", ...INSIGHT_KEYS] as const;
/** PresetQ (obs_range.go): the selection a date preset keeps, on top of Q. */
export const PRESET_KEYS = ["by", "g", "status", "q", "view", "stage", ...INSIGHT_KEYS] as const;

export const Carry = { Q: "q", Reset: "reset", Theme: "theme", Preset: "preset" } as const;
export type CarryKind = (typeof Carry)[keyof typeof Carry];

/** Go's url.QueryEscape: everything but letters, digits and -_.~ is escaped; a space is "+". */
function escape(s: string): string {
  return encodeURIComponent(s)
    .replace(/[!'()*]/g, (c) => "%" + c.charCodeAt(0).toString(16).toUpperCase())
    .replace(/%20/g, "+");
}

/** Go's url.Values.Encode: keys sorted, one pair per value. */
export function encode(v: URLSearchParams): string {
  const keys = [...new Set(v.keys())].sort();
  return keys.flatMap((k) => v.getAll(k).map((x) => `${escape(k)}=${escape(x)}`)).join("&");
}

function link(path: string, v: URLSearchParams): string {
  const q = encode(v);
  return q ? `${path}?${q}` : path;
}

function toParams(current: string | URLSearchParams): URLSearchParams {
  return typeof current === "string" ? new URLSearchParams(current.includes("?") ? current.slice(current.indexOf("?") + 1) : current) : current;
}

/**
 * The filters Q keeps, read from the current query (the server reads them from its page). days is kept when it is in
 * the query and no custom range is (Q writes days when it is not the default 30 or was set; absent means 30).
 */
function qBase(cur: URLSearchParams): URLSearchParams {
  const v = new URLSearchParams();
  const custom = cur.get(Key.From) || cur.get(Key.To);
  for (const k of Q_KEYS) {
    const x = cur.get(k);
    if (!x || (k === Key.Days && custom)) continue;
    v.set(k, x);
  }
  return v;
}

/** Set (or with null, delete) keys on a link; a days change drops from and to, as Q does. */
function apply(v: URLSearchParams, changes: Record<string, string | null>): URLSearchParams {
  for (const [k, x] of Object.entries(changes)) {
    if (k === Key.Days) {
      v.delete(Key.From);
      v.delete(Key.To);
    }
    if (x == null) v.delete(k);
    else v.set(k, x);
  }
  return v;
}

/** withQuery: href with keys set or (null) removed, written the way the server writes its links. */
export function withQuery(href: string, changes: Record<string, string | null>): string {
  const i = href.indexOf("?");
  const path = i < 0 ? href : href.slice(0, i);
  return link(path, apply(toParams(i < 0 ? "" : href.slice(i + 1)), changes));
}

/**
 * carry: a link to path that keeps what upstream's helper of that kind keeps from the current query, plus changes.
 * Q: the filters. Theme: the filters and the selection (THEME_KEYS). Preset: the filters and PRESET_KEYS. Reset:
 * only RESET_KEYS, no filter.
 */
export function carry(current: string | URLSearchParams, kind: CarryKind, path: string, changes: Record<string, string | null> = {}): string {
  const cur = toParams(current);
  if (kind === Carry.Reset) {
    const v = new URLSearchParams();
    for (const k of RESET_KEYS) {
      const x = cur.get(k);
      if (x) v.set(k, x);
    }
    return link(path, apply(v, changes));
  }
  const v = qBase(cur);
  const extra = kind === Carry.Theme ? THEME_KEYS : kind === Carry.Preset ? PRESET_KEYS : [];
  for (const k of extra) {
    const x = cur.get(k);
    if (x) v.set(k, x);
  }
  return link(path, apply(v, changes));
}
