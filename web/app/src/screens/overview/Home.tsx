import { cn } from "@/lib/utils";
import { Button } from "@/ui";
import { StatusBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { dur, fp, short, usd, when } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { Card, Fold, Table, td, tdNum } from "../task/parts.tsx";
import { derivedOf, pageOf, zip } from "../work/common.tsx";
import { Muted } from "../work/TaskTable.tsx";
import { HomeText as T } from "./text.ts";
import { HomeTab, NeedKind, OverviewDerived, OverviewPage, PORTFOLIO_ALL, type Agents, type HomeDerived, type HomePage, type Need, type NowPage, type NowTop } from "./types.ts";

const warn = "text-amber-700 dark:text-amber-400";

function Roles({ a }: { a: Agents }) {
  return (
    <>
      <dl className="flex gap-6">
        {[
          [T.Boss, a.Boss, a.BossTone],
          [T.Planner, a.Planner, a.PlannerTone],
        ].map(([k, v, tone]) => (
          <div key={k}>
            <dt className="text-xs text-muted-foreground">{k}</dt>
            <dd>
              <StatusBadge tone={tone ?? ""}>{v}</StatusBadge>
            </dd>
          </div>
        ))}
      </dl>
      <Muted>{T.BossWhy(a.BossWhy)}</Muted>
      {a.Project && <p className="text-sm text-muted-foreground">{T.ServeAll}</p>}
    </>
  );
}

/** home.html "inbox": what waits for the owner. Read-only: the answer and approve controls show disabled. */
function Inbox({ h, x }: { h: HomePage; x: HomeDerived }) {
  const rows = h.Inbox ?? [];
  return (
    <section id="inbox" aria-labelledby="inbox-h" className="rounded-md border p-4 space-y-3">
      <div className="flex items-baseline gap-2">
        <h2 id="inbox-h" className="font-semibold">
          {T.NeedsYou}
        </h2>
        <span className="tabular-nums text-muted-foreground">{h.Waiting}</span>
        {h.Signed && <StatusBadge tone={Tone.Ok}>{T.SignedIn}</StatusBadge>}
      </div>
      {!h.Signed && rows.length > 0 && <p className="text-sm">{T.SignIn}</p>}
      {h.Signed && rows.length > 0 && <Muted>{T.WritesLater}</Muted>}
      {h.InboxUnset && <p className="text-destructive">{h.InboxUnset}</p>}
      {rows.length > 0 ? (
        <ul className="space-y-3">
          {zip(rows, x.inbox, T.NeedsYou).map(({ a: r, b: v }) => (
            <li key={r.Anchor} id={r.Anchor} className="space-y-1 rounded border p-3">
              <p className="flex flex-wrap items-center gap-2">
                {r.TaskHref ? (
                  <a href={r.TaskHref}>
                    <code>{r.task}</code> {r.Name}
                  </a>
                ) : (
                  <>
                    {r.task && <code>{r.task}</code>} <span>{r.Name}</span>
                  </>
                )}
                {r.Held || r.kind === NeedKind.Held ? <StatusBadge tone={Tone.Warn}>{T.Held}</StatusBadge> : <StatusBadge tone={Tone.You}>{T.Question}</StatusBadge>}
                {r.T3 && <StatusBadge tone={Tone.Bad}>{T.T3}</StatusBadge>}
                {r.Release && <StatusBadge tone={Tone.Bad}>{T.Release(r.Release)}</StatusBadge>}
              </p>
              <p className="flex flex-wrap gap-3 text-xs text-muted-foreground">
                {r.age_sec ? (
                  <span>
                    {v.need_word} {dur(r.age_sec)}
                  </span>
                ) : null}
                {r.ask ? <span>{T.QuestionN(r.ask)}</span> : null}
                {r.project && <span>{r.project}</span>}
              </p>
              {r.kind === NeedKind.Held && r.Why && <p>{T.HeldWhy(r.Why)}</p>}
              {r.Preview ? (
                <>
                  <p className="whitespace-pre-wrap">{r.Preview}</p>
                  <Fold summary={T.FullQuestion}>{() => <p className="whitespace-pre-wrap">{r.Text}</p>}</Fold>
                </>
              ) : (
                (r.kind !== NeedKind.Held || r.Text !== r.Why) && <p className="whitespace-pre-wrap">{r.Text}</p>
              )}
              <div className="flex flex-wrap items-center gap-2 text-sm">
                {v.prompts_href && (
                  <>
                    <a className="underline" href={v.prompts_href}>
                      {T.Prompts}
                    </a>
                    <a className="underline" href={v.investigate_href}>
                      {T.Investigate}
                    </a>
                  </>
                )}
                {h.Signed && r.Held && (
                  <>
                    <Button size="sm" disabled>
                      {T.Approve}
                    </Button>
                    {!r.Approve && <Muted>{r.NoApprove}</Muted>}
                    <Button size="sm" disabled>
                      {T.KeepHolding}
                    </Button>
                  </>
                )}
                {h.Signed &&
                  r.Open &&
                  (r.Options ?? []).map((o) => (
                    <Button key={o.Answer} size="sm" disabled>
                      {T.AnswerOption(o.Label)}
                    </Button>
                  ))}
                {h.Signed && r.Open && (
                  <Button size="sm" disabled>
                    {T.WriteAnswer}
                  </Button>
                )}
                {v.pr_href && (
                  <a className="underline" href={v.pr_href} rel="noreferrer">
                    {T.OpenPR(r.PRN)}
                  </a>
                )}
              </div>
            </li>
          ))}
        </ul>
      ) : (
        !h.InboxUnset && <Muted>{T.InboxEmpty}</Muted>
      )}
      {h.MoreLine && <Muted>{h.MoreLine}</Muted>}
    </section>
  );
}

function LookList({ rows, x }: { rows: Need[]; x: HomeDerived }) {
  return (
    <ul className="space-y-1">
      {zip(rows, x.look, T.Look).map(({ a: n, b: v }, i) => (
        <li key={i} className="flex flex-wrap items-baseline gap-2">
          {v.href && <a href={v.href}>{n.title || n.task}</a>}
          <span className={n.kind === NeedKind.Stuck ? warn : "text-destructive"}>
            {n.kind === NeedKind.Failed ? T.LookFailed : n.kind === NeedKind.Stuck ? T.LookStuck : v.all_projects ? T.LookAll : ""}
            {n.text}
          </span>
          {n.title && <code>{n.task}</code>}
          {n.kind === NeedKind.Failed && n.age_sec ? <Muted>{T.Ago(dur(n.age_sec))}</Muted> : null}
        </li>
      ))}
    </ul>
  );
}

function Look({ head, h, x, filtered }: { head: NowTop | undefined; h: HomePage | undefined; x: HomeDerived; filtered: boolean }) {
  return (
    <>
      {head && (
        <section aria-labelledby="current-work-h" className="rounded-md border p-4 space-y-2">
          <div className="flex items-baseline justify-between">
            <h2 id="current-work-h" className="font-semibold">
              {T.CurrentWork(head.Project)}
            </h2>
            <a href={`${x.activity_href}#home-sections`}>{T.AgentDetails}</a>
          </div>
          <dl className="flex gap-6">
            {[
              [T.HeadCounts.Working, head.Counts.working],
              [T.HeadCounts.CI, head.Counts.ci],
              [T.HeadCounts.Merge, head.Counts.merge],
            ].map(([k, v]) => (
              <div key={k}>
                <dt className="text-xs text-muted-foreground">{k}</dt>
                <dd className="text-lg font-semibold tabular-nums">{v}</dd>
              </div>
            ))}
          </dl>
          {h?.Agents && <Roles a={h.Agents} />}
        </section>
      )}
      {h && (
        <section aria-labelledby="usage-h" className="rounded-md border p-4 space-y-2">
          <div className="flex items-baseline gap-2">
            <h2 id="usage-h" className="font-semibold">
              {T.Usage}
            </h2>
            {h.Project && <Muted>{T.PlanAll}</Muted>}
            <a className="ml-auto" href={x.spend_href}>
              {T.SpendTokens}
            </a>
          </div>
          {h.Usage?.length ? (
            h.Usage.map((m) => (
              <div key={m.Label} className="grid grid-cols-[10rem_1fr_auto] items-center gap-2 text-sm">
                <span>{m.Label}</span>
                {m.Has ? <meter min={0} max={100} value={m.Value} low={m.Low} high={m.High} optimum={0} aria-label={m.Aria} className="w-full" /> : <span />}
                <span>
                  {m.Text}
                  {m.Word && (
                    <>
                      {" · "}
                      <b className={cn(m.Tone === Tone.Warn && warn, m.Tone === Tone.Bad && "text-destructive")}>{m.Word}</b>
                    </>
                  )}
                </span>
                <span className="col-span-3 text-xs text-muted-foreground">{m.Sub}</span>
              </div>
            ))
          ) : (
            <p>
              {T.NoUsage} <a href={x.limits_href}>{T.SeeLimits}</a>.
            </p>
          )}
          <p>
            <span className="text-muted-foreground">{T.SpentToday(h.Project)}</span> <b>{x.spent_today}</b>{" "}
            <Muted>{h.Project ? T.ThisWeekAll(x.spent_week, x.all_week, x.week_cap) : T.ThisWeek(x.spent_week, x.week_cap)}</Muted>
          </p>
        </section>
      )}
      <Card id="look" title={T.Look}>
        {head ? (
          head.Look?.length ? (
            <>
              <LookList rows={head.Look} x={x} />
              {head.More > 0 && (
                <Muted>
                  {T.AndMore(head.More)} <a href={x.board_href}>{T.SeeBoard}</a>.
                </Muted>
              )}
            </>
          ) : (
            <Muted>{T.LookEmpty}</Muted>
          )
        ) : (
          <Muted>
            {T.LookHidden} {filtered ? T.ClearFilter : T.ReloadRetry}
          </Muted>
        )}
      </Card>
    </>
  );
}

function Activity({ env, h, n, x, pf }: { env: ScreenProps["env"]; h: HomePage | undefined; n: NowPage; x: HomeDerived; pf: boolean }) {
  const days = pageOf<number>(env, OverviewPage.Days) ?? 0;
  const tz = env.tz_offset_min;
  const a = h?.Agents;
  const all = pf && <Muted> {T.AllProjects}</Muted>;
  return (
    <>
      {a && (
        <section aria-labelledby="agents-h" className="rounded-md border p-4 space-y-2">
          <div className="flex items-baseline gap-2">
            <h2 id="agents-h" className="font-semibold">
              {T.Agents}
            </h2>
            <Muted>{T.AgentsN(a.Rows?.length ?? 0, a.Project)}</Muted>
            <a className="ml-auto" href={x.agents_href}>
              {T.AllAgents}
            </a>
          </div>
          <Roles a={a} />
          {a.Rows?.length ? (
            <Table label={T.AgentsTable} heads={[...T.ACol]} numeric={[3]}>
              {a.Rows.map((r, i) => (
                <tr key={i}>
                  <td className={td}>{r.Href ? <a href={r.Href}>{r.Name}</a> : r.Name}</td>
                  <td className={td}>
                    <StatusBadge tone="">{r.Role}</StatusBadge>
                  </td>
                  <td className={td}>{r.Machine}</td>
                  <td className={tdNum}>{r.Elapsed}</td>
                  <td className={td}>
                    {r.Activity}
                    {r.Href && (
                      <span className="block text-xs">
                        <a href={`${r.HistoryHref || r.Href}#steps`}>{T.Prompts}</a>
                        {r.InvestigateHref && (
                          <>
                            {" · "}
                            <a href={r.InvestigateHref}>{T.Investigate}</a>
                          </>
                        )}
                      </span>
                    )}
                  </td>
                </tr>
              ))}
            </Table>
          ) : (
            <Muted>
              {T.AgentsEmpty}
              {a.Unread && ` ${a.Unread}`}
            </Muted>
          )}
        </section>
      )}
      <Card id="running" title={T.Running}>
        {n.running?.length ? (
          <Table label={T.Running} heads={[...T.RCol]} numeric={[5, 6, 7]}>
            {zip(n.running, x.running, T.Running).map(({ a: r, b: v }) => (
              <tr key={r.key ?? r.task}>
                <td className={td}>
                  <a href={v.href}>{r.task}</a>
                </td>
                <td className={td}>
                  {r.title}
                  {r.key && (
                    <span className="block text-xs">
                      <a href={v.history_href}>{T.Prompts}</a> · <a href={v.investigate_href}>{T.Investigate}</a>
                    </span>
                  )}
                </td>
                <td className={td}>{r.machine}</td>
                <td className={td}>{r.project}</td>
                <td className={td}>{r.stage}</td>
                <td className={tdNum}>{dur(r.age_sec)}</td>
                <td className={tdNum}>{r.sessions}</td>
                <td className={tdNum}>{v.cost}</td>
              </tr>
            ))}
          </Table>
        ) : (
          <Muted>{T.RunningEmpty}</Muted>
        )}
      </Card>
      <section aria-labelledby="planner-h" className="rounded-md border p-4 space-y-2">
        <h2 id="planner-h" className="font-semibold">
          {T.Planner}
          {all}
        </h2>
        {n.planner?.length ? (
          <Table label={T.Planner} heads={T.PCol(days)} numeric={[4, 5]}>
            {n.planner.map((r, i) => (
              <tr key={i}>
                <td className={td}>{r.machine}</td>
                <td className={td}>{r.last_event}</td>
                <td className={td}>{when(r.last_at, tz)}</td>
                <td className={td}>
                  <a href={x.planner_href[i]}>
                    <code>{short(r.session)}</code>
                  </a>
                </td>
                <td className={tdNum}>{r.sessions}</td>
                <td className={tdNum}>{x.planner_cost[i]}</td>
              </tr>
            ))}
          </Table>
        ) : (
          <Muted>{T.PlannerEmpty}</Muted>
        )}
      </section>
      <section aria-labelledby="machines" className="rounded-md border p-4 space-y-2">
        <h2 id="machines" className="font-semibold">
          {T.Machines}
          {all}
        </h2>
        {x.no_machine_events ? (
          <Muted>{T.NoMachines}</Muted>
        ) : (
          <Table label={T.Machines} heads={T.MCol(days)} numeric={[4, 5]}>
            {zip(n.machines ?? [], x.machines, T.Machines).map(({ a: m, b: v }) => (
              <tr key={m.machine}>
                <td className={td}>
                  <a href={v.href}>{m.machine}</a>
                </td>
                <td className={td}>{m.local ? T.ThisMachine : m.path ? T.Pulled : T.Dash}</td>
                <td className={td}>
                  {v.last_age ? (
                    <>
                      {when(m.Last, tz)} <Muted>{T.Ago(v.last_age)}</Muted>
                      {v.last_stale && <span className={warn}> {T.Stale}</span>}
                    </>
                  ) : m.Last ? (
                    when(m.Last, tz)
                  ) : (
                    T.Dash
                  )}
                </td>
                <td className={td}>
                  {v.pulled_age && m.pulled ? (
                    <>
                      {when(m.pulled, tz)} <Muted>{T.Ago(v.pulled_age)}</Muted>
                      {v.pulled_stale && <span className={warn}> {T.Stale}</span>}
                    </>
                  ) : (
                    T.Dash
                  )}
                </td>
                <td className={tdNum}>{m.proof_runs || T.Dash}</td>
                <td className={tdNum}>{m.proof_runs ? fp(m.proof_minutes) : T.Dash}</td>
              </tr>
            ))}
          </Table>
        )}
      </section>
    </>
  );
}

function Results({ env, h, n, x }: { env: ScreenProps["env"]; h: HomePage | undefined; n: NowPage; x: HomeDerived }) {
  const days = pageOf<number>(env, OverviewPage.Days) ?? 0;
  const s = h?.Shipped;
  return (
    <>
      {h && s && (
        <section aria-labelledby="shipped-h" className="space-y-2">
          <div className="flex items-baseline justify-between">
            <h2 id="shipped-h" className="font-semibold">
              {T.Shipped(h.Project)}
            </h2>
            <a href={x.changelog_href}>{T.Changelog}</a>
          </div>
          <div className="grid gap-3 md:grid-cols-3">
            <div className="rounded-md border p-3">
              <div className="text-xs text-muted-foreground">{T.MergedWeek}</div>
              <div className="text-lg font-semibold tabular-nums">{s.Week}</div>
              <div className="text-xs text-muted-foreground">{T.Today(s.Today)}</div>
              {s.Spark && (
                <svg viewBox="0 0 160 24" preserveAspectRatio="none" role="img" aria-label={s.SparkLabel} className="h-6 w-full fill-none stroke-primary">
                  <polyline points={s.Spark} vectorEffect="non-scaling-stroke" />
                </svg>
              )}
            </div>
            <div className="rounded-md border p-3">
              <div className="text-xs text-muted-foreground">{T.FirstTry}</div>
              <div className="text-lg font-semibold">{s.FirstTry}</div>
              <div className="text-xs text-muted-foreground">{s.HasMerges ? T.FirstSub(s.FirstCohort.first_try, s.FirstCohort.merged, s.FirstDef, s.Days) : T.NoMerge(s.Days)}</div>
            </div>
            <div className="rounded-md border p-3">
              <div className="text-xs text-muted-foreground">{T.Median}</div>
              <div className="text-lg font-semibold">{s.Median}</div>
              <div className="text-xs text-muted-foreground">{T.MedianSub(s.Days)}</div>
            </div>
          </div>
        </section>
      )}
      <Card id="projects" title={T.Projects}>
        {n.projects?.length ? (
          <>
            <Table label={T.Projects} heads={T.PrCol(days)} numeric={[1, 2, 3, 4, 5, 6, 7, 8, 9, 10]}>
              {zip(n.projects, x.portfolio_cost, T.Projects).map(({ a: l, b: c }, i) => (
                <tr key={l.project} className={cn(l.project === PORTFOLIO_ALL && "border-t font-medium")}>
                  <td className={td}>
                    {l.project === PORTFOLIO_ALL ? T.AllProjectsRow : <a href={x.portfolio_href[i]}>{l.project}</a>}
                    {l.cost_pending ? <span className={warn}> {T.Pending(l.cost_pending)}</span> : null}
                  </td>
                  <td className={tdNum}>{l.merged}</td>
                  <td className={tdNum}>{l.usd_per_merged_pr ? usd(l.usd_per_merged_pr) : T.Dash}</td>
                  <td className={tdNum}>{fp(l.two_plus_rounds_pct)}</td>
                  <td className={tdNum}>{fp(l.median_hours_to_merge)}</td>
                  <td className={tdNum}>{l.tasks}</td>
                  <td className={tdNum}>{l.active}</td>
                  <td className={tdNum}>{c[0]}</td>
                  <td className={tdNum}>{c[1]}</td>
                  <td className={tdNum}>{c[2]}</td>
                  <td className={tdNum}>{l.open_asks}</td>
                </tr>
              ))}
            </Table>
            <Fold summary={T.HowCounted}>{() => <Muted>{T.HowCountedText}</Muted>}</Fold>
          </>
        ) : (
          <Muted>{T.ProjectsEmpty}</Muted>
        )}
      </Card>
    </>
  );
}

/** / and /now (now.html with home.html): the head, the inbox, then one of three tabs. */
export function Home({ env }: ScreenProps) {
  const head = pageOf<NowTop>(env, OverviewPage.Head) ?? undefined;
  const h = pageOf<HomePage>(env, OverviewPage.Home) ?? undefined;
  const n = pageOf<NowPage>(env, OverviewPage.Now);
  const tab = pageOf<string>(env, OverviewPage.Tab);
  const x = derivedOf<HomeDerived>(env, OverviewDerived.Home);
  if (!n || !x) return null;
  const sel = env.page.Sel as Record<string, string[]> | undefined;
  const filtered = !!(sel?.machine?.[0] || sel?.harness?.[0]);
  const pf = !!pageOf<string>(env, OverviewPage.PFilter);
  return (
    <div className="space-y-4">
      {head ? (
        <section aria-label={T.Summary} className="space-y-2">
          <p className="text-lg">{head.Lead}</p>
          <dl className="flex flex-wrap gap-6 text-sm">
            {(
              [
                [T.HeadCounts.Working, head.Counts.working],
                [T.HeadCounts.CI, head.Counts.ci],
                [T.HeadCounts.Merge, head.Counts.merge],
                [T.HeadCounts.Held, head.Counts.held],
                [T.HeadCounts.Planner, <span key="p" className={cn(head.PlannerBad && "text-destructive")}>{head.Planner}</span>],
                [T.HeadCounts.Spent, usd(head.Spent)],
                [T.HeadCounts.Results, head.Results],
              ] as const
            ).map(([k, v]) => (
              <div key={k}>
                <dt className="text-xs text-muted-foreground">{k}</dt>
                <dd className="tabular-nums">{v}</dd>
              </div>
            ))}
          </dl>
        </section>
      ) : (
        <Muted>{filtered ? T.NoHeadFilter : T.NoHead}</Muted>
      )}
      {h?.Flash && (
        <p role={h.FlashBad ? "alert" : "status"} className={cn(h.FlashBad && "text-destructive")}>
          {h.Flash}
        </p>
      )}
      {h && <Inbox h={h} x={x} />}
      <nav id="home-sections" aria-label={T.Sections} className="flex gap-1 text-sm">
        {x.tabs.map((t) => (
          <a key={t.Key} href={`${t.href}#home-sections`} aria-current={t.current ? "true" : undefined} title={t.Hint} className={cn("rounded-full border px-3 py-1", t.current && "bg-primary text-primary-foreground")}>
            {t.Label}
            {t.N && <span className={cn("ml-1 tabular-nums", t.N !== "0" && t.Tone === Tone.Bad && "text-destructive")}>{t.N}</span>}
          </a>
        ))}
      </nav>
      {tab === HomeTab.Activity ? (
        <Activity env={env} h={h} n={n} x={x} pf={pf} />
      ) : tab === HomeTab.Results ? (
        <Results env={env} h={h} n={n} x={x} />
      ) : (
        <Look head={head} h={h} x={x} filtered={filtered} />
      )}
    </div>
  );
}
