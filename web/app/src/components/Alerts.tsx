import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import type { Envelope } from "../api.ts";

/** derived.alerts and derived.boss of Home (go/internal/hm/fork_alerts_view.go). Read only: an alert closes when its cause is gone. */
export const ALERTS_DERIVED = "alerts";
export const BOSS_DERIVED = "boss";
export const ALERTS_ANCHOR = "alerts";
const HOME_ALERTS = `/#${ALERTS_ANCHOR}`;

export interface OpenAlert {
  kind: string;
  ref: string;
  since: string;
  link: string;
  age: string;
}

export interface BossState {
  on: boolean;
  last_wake: string;
  pending: string;
  pending_since: string;
}

/** Readable labels of the alert kinds (upstream's hivemill-* and the fork's boss alerts). */
export const AlertKind = {
  BossWake: "boss-wake-undeliverable",
  BossStale: "boss-work-stale",
  Planner: "hivemill-planner",
  Blocked: "hivemill-blocked",
  Held: "hivemill-held",
  CI: "hivemill-ci",
  Asks: "hivemill-asks",
  Idle: "hivemill-idle",
  Digest: "hivemill-digest",
} as const;

const LABELS: Record<string, string> = {
  [AlertKind.BossWake]: "The boss cannot be woken",
  [AlertKind.BossStale]: "Boss work left unanswered",
  [AlertKind.Planner]: "Planner problem",
  [AlertKind.Blocked]: "Blocked tasks",
  [AlertKind.Held]: "Held runs",
  [AlertKind.CI]: "CI problem",
  [AlertKind.Asks]: "Questions waiting for you",
  [AlertKind.Idle]: "The factory is idle",
  [AlertKind.Digest]: "Digest",
};

export const AlertText = {
  label: (kind: string) => LABELS[kind] ?? `Alert: ${kind}`,
  Banner: (n: number) => (n === 1 ? "1 open alert" : `${n} open alerts`),
  BannerLabel: "Open alerts",
  SeeAll: "See the list",
  Card: "Open alerts",
  None: "No open alert.",
  Age: (age: string) => `open ${age}`,
  Boss: "Boss",
  BossOff: "off",
  BossReachable: (last: string) => (last ? `reachable, last woken ${last}` : "reachable"),
  BossPending: (why: string, since: string) => (since ? `cannot be woken since ${since}: ${why}` : `cannot be woken: ${why}`),
} as const;

/** The banner above every screen while an alert is open: the count, the most important kind, a link to the list. */
export function AlertBanner({ env }: { env: Envelope }) {
  const a = env.nav.alerts;
  if (!a || a.open <= 0) return null;
  return (
    <section role="status" aria-label={AlertText.BannerLabel} className="rounded-md border border-amber-500 bg-amber-500/10 p-3">
      <p>
        <b>{AlertText.Banner(a.open)}</b>: {AlertText.label(a.worst)}. <a href={HOME_ALERTS}>{AlertText.SeeAll}</a>
      </p>
    </section>
  );
}

/** Home's "Open alerts" card and the Boss line; nothing without derived.alerts. */
export function HomeAlerts({ env }: { env: Envelope }) {
  const list = env.derived[ALERTS_DERIVED] as OpenAlert[] | undefined;
  const boss = env.derived[BOSS_DERIVED] as BossState | undefined;
  if (!list) return null;
  return (
    <section id={ALERTS_ANCHOR} aria-labelledby="alerts-h" className={cn(PANEL, "p-3 space-y-2")}>
      <h2 id="alerts-h" className="font-semibold">
        {AlertText.Card}
      </h2>
      {list.length ? (
        <ul className="text-sm space-y-1">
          {list.map((a) => (
            <li key={`${a.kind} ${a.ref}`}>
              <b>{AlertText.label(a.kind)}</b> <code>{a.ref}</code> <span className="text-muted-foreground">{AlertText.Age(a.age)}</span>
              {a.link && <code className="ml-2 text-xs">{a.link}</code>}
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm">{AlertText.None}</p>
      )}
      {boss && (
        <p className="text-sm">
          <b>{AlertText.Boss}:</b>{" "}
          {!boss.on ? AlertText.BossOff : boss.pending ? AlertText.BossPending(boss.pending, boss.pending_since) : AlertText.BossReachable(boss.last_wake)}
        </p>
      )}
    </section>
  );
}
