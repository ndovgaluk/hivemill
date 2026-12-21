/**
 * Upstream's template helpers (go/internal/hm, obsFuncs in obs_http.go and its init() additions), for the React
 * screens: the same input gives the same text. Pinned by go/internal/hm/fork_format_cases_test.go, which writes the
 * Go output into src/__tests__/format-cases.json; format.test.ts runs these on that file.
 */

const MISSING = "-";
const ZERO_AGE = "0s";
const SEC_HOUR = 3600;
const SEC_MIN = 60;
const MS_SEC = 1000;
const SHORT_LEN = 8;
const MB_PER_GB = 1024;
const MIN_MS = 60_000;

const Unit = { Hour: "h", Min: "m", Sec: "s", K: "k", M: "M", B: "B", GB: " GB", Pct: "%" } as const;
const Money = { Sign: "-", Symbol: "$", Group: ",", Point: "." } as const;

/** Go's time.RFC3339 as time.Parse accepts it (a "Z" or a numeric offset, optional fraction). */
const RFC3339 = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/;
const DAY = /^(\d{4})-(\d{2})-(\d{2})$/;
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"] as const;

/** fmt's %.Nf: like toFixed, but an exact tie rounds to the even digit (toFixed rounds it away from zero). */
export function fixed(x: number, digits: number): string {
  const s = x.toFixed(digits);
  const exact = Math.abs(x).toFixed(100); // the double's decimal expansion (exact for the values formatted here)
  const point = exact.indexOf(Money.Point);
  const rest = exact.slice(point + 1 + digits);
  if (rest[0] !== "5" || /[^0]/.test(rest.slice(1))) return s;
  const kept = exact.slice(0, point + 1 + digits).replace(/\.$/, "");
  if (Number(kept.at(-1)) % 2 === 1) return s; // odd: away from zero is the even neighbour
  return (x < 0 && Number(kept) !== 0 ? Money.Sign : "") + kept;
}

/** commas (obs_chart.go): 1234567 is 1,234,567. */
function commas(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, Money.Group);
}

/** usd (obs_chart.go): $1,234.50; a sign only when the rounded cents are not zero. */
export function usd(f: number): string {
  const cents = Math.round(Math.abs(f) * 100);
  const sign = f < 0 && cents > 0 ? Money.Sign : "";
  return `${sign}${Money.Symbol}${commas(Math.floor(cents / 100))}${Money.Point}${String(cents % 100).padStart(2, "0")}`;
}

/** dur (obs_pages.go): seconds as "1h 05m", "12m" or "40s". */
export function dur(sec: number): string {
  if (sec >= SEC_HOUR) return `${Math.trunc(sec / SEC_HOUR)}${Unit.Hour} ${String(Math.trunc((sec % SEC_HOUR) / SEC_MIN)).padStart(2, "0")}${Unit.Min}`;
  if (sec >= SEC_MIN) return `${Math.trunc(sec / SEC_MIN)}${Unit.Min}`;
  return `${sec}${Unit.Sec}`;
}

/** fp (report.go): %.2f, or "-". */
export function fp(v: number | null | undefined): string {
  return v == null ? MISSING : fixed(v, 2);
}

/** short (obs_http.go): the first 8 characters. */
export function short(s: string): string {
  return s.length > SHORT_LEN ? s.slice(0, SHORT_LEN) : s;
}

/** tokens (obs_http.go): 1.2B, 3.4M, 56k or the plain count. */
export function tokens(n: number): string {
  if (n >= 1e9) return fixed(n / 1e9, 1) + Unit.B;
  if (n >= 1e6) return fixed(n / 1e6, 1) + Unit.M;
  if (n >= 1e3) return fixed(n / 1e3, 0) + Unit.K;
  return String(n);
}

/** parseTS (obs.go): RFC 3339 or nothing. */
function parseTS(ts: string): number | null {
  if (!RFC3339.test(ts)) return null;
  const ms = Date.parse(ts);
  return Number.isNaN(ms) ? null : ms;
}

const pad2 = (n: number) => String(n).padStart(2, "0");

/**
 * The server's local time as UTC fields of a Date. shortcut: one offset for every time (tz_offset_min, taken at the
 * envelope's now), so a time across a daylight-saving change is an hour off; send the zone name if that matters.
 */
function serverTime(ms: number, tzOffsetMin: number): Date {
  return new Date(Math.trunc(ms / MS_SEC) * MS_SEC + tzOffsetMin * MIN_MS);
}

/** when (obs_http.go): "2006-01-02 15:04" in the server's zone; text that is not a time comes back as it is. */
export function when(ts: string, tzOffsetMin: number): string {
  const ms = parseTS(ts);
  if (ms == null) return ts;
  const t = serverTime(ms, tzOffsetMin);
  return `${t.getUTCFullYear()}-${pad2(t.getUTCMonth() + 1)}-${pad2(t.getUTCDate())} ${pad2(t.getUTCHours())}:${pad2(t.getUTCMinutes())}`;
}

/** clock (obs_http.go): "15:04" in the server's zone. */
export function clock(ts: string, tzOffsetMin: number): string {
  const ms = parseTS(ts);
  if (ms == null) return ts;
  const t = serverTime(ms, tzOffsetMin);
  return `${pad2(t.getUTCHours())}:${pad2(t.getUTCMinutes())}`;
}

/** AsOfText (obs_usage.go): "15:04:05" in the server's zone. */
export function asOf(ts: string, tzOffsetMin: number): string {
  const ms = parseTS(ts);
  if (ms == null) return ts;
  const t = serverTime(ms, tzOffsetMin);
  return `${pad2(t.getUTCHours())}:${pad2(t.getUTCMinutes())}:${pad2(t.getUTCSeconds())}`;
}

/** ago (obs_http.go): dur since ts, counted to the envelope's now (Go uses its own clock); "0s" for a future time. */
export function ago(ts: string, now: string): string {
  const t = parseTS(ts);
  const n = parseTS(now);
  if (t == null || n == null || n < t) return ZERO_AGE;
  return dur(Math.trunc((n - t) / MS_SEC));
}

/** took (obs_http.go): how long a session ran; "" while it runs. */
export function took(start: string, end: string): string {
  const a = parseTS(start);
  const b = parseTS(end);
  if (a == null || b == null || b < a) return "";
  return dur(Math.trunc((b - a) / MS_SEC));
}

/** plural (obs_board_page.go): "1 task", "3 tasks". */
export function plural(n: number, one: string, many: string): string {
  return n === 1 ? `1 ${one}` : `${n} ${many}`;
}

/** memGB (obs_shell.go): MB as "1.5 GB"; "" when unknown. */
export function memGB(mb: number | null | undefined): string {
  return mb == null ? "" : fixed(mb / MB_PER_GB, 1) + Unit.GB;
}

/** prNum (obs_http.go): the last path segment of a PR address. */
export function prNum(u: string): string {
  return u.slice(u.lastIndexOf("/") + 1);
}

/** qlPct (obs_quality.go): a whole percent, or "-". */
export function qlPct(v: number | null | undefined): string {
  return v == null ? MISSING : fixed(v, 0) + Unit.Pct;
}

/** qlDur (obs_quality.go): dur, or "-". */
export function qlDur(v: number | null | undefined): string {
  return v == null ? MISSING : dur(v);
}

/** insDay (dayText, obs_chart.go) with the one layout the templates use, "2 Jan"; text that is not a day as it is. */
export function insDay(day: string): string {
  const m = DAY.exec(day);
  if (!m) return day;
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])));
  if (d.getUTCMonth() !== Number(m[2]) - 1) return day; // 2026-02-30: time.Parse refuses it
  return `${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]}`;
}
