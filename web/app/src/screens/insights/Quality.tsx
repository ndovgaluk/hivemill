import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { BarSeries, Gauge } from "../../components/charts/Charts.tsx";
import { fp, insDay, qlDur, qlPct, usd, when } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { Card, Fold, Table, td, tdNum } from "../task/parts.tsx";
import { derivedOf, pageOf, zip } from "../work/common.tsx";
import { Note, TaskCell } from "./Flow.tsx";
import { FlowText, QualityText as T } from "./text.ts";
import { InsightsDerived, InsightsPage, REJECT_SOURCES, type QualityDerived, type QualityPage } from "./types.ts";

const chipWarn = "rounded-full border border-amber-500 px-2 text-xs";

/** /quality (quality.html): the headline tiles, bouncing runs, rejections by source and per week, projects, churn. */
export function Quality({ env }: ScreenProps) {
  const q = pageOf<QualityPage>(env, InsightsPage.Quality);
  const x = derivedOf<QualityDerived>(env, InsightsDerived.Quality);
  if (!q || !x) return null;
  const pf = pageOf<string>(env, InsightsPage.PFilter) ?? "";
  const tz = env.tz_offset_min;
  const bouncing = q.bouncing ?? [];
  const projects = q.projects ?? [];
  const churn = q.churn ?? [];
  const wider = x.wider_href ? (
    <>
      {" "}
      <a href={x.wider_href}>{FlowText.ShowWider(x.range.wider)}</a>.
    </>
  ) : null;
  return (
    <div className="space-y-3">
      <p>
        {T.Lede(x.range.text, pf, q.days)}
        {x.no_prev && T.NoPrev(q.days)}
      </p>
      <section id="q-figures" aria-labelledby="q-figures-h" className={cn(PANEL, "space-y-2 p-3")}>
        <div className="flex items-baseline gap-2">
          <h2 id="q-figures-h" className="font-semibold">
            {T.Figures}
          </h2>
          <span className="text-muted-foreground">{T.Days(q.days)}</span>
        </div>
        <dl className="grid gap-3 md:grid-cols-4">
          {q.tiles.map((t, i) => (
            <div key={t.label}>
              <dt className="text-xs text-muted-foreground">{t.label}</dt>
              <dd className="space-y-1">
                {i === 0 && x.gauge_pct !== null ? <Gauge pct={x.gauge_pct} label={T.GaugeLabel(x.gauge_pct)} /> : <span className="text-lg font-semibold">{t.value}</span>}
                <span className="block text-xs text-muted-foreground">
                  {t.sub}
                  {t.delta && ` · ${t.delta}`}
                </span>
              </dd>
            </div>
          ))}
        </dl>
      </section>
      <section aria-labelledby="q-bouncing" className={cn(PANEL, "space-y-2 p-3")}>
        <div className="flex items-baseline gap-2">
          <h2 id="q-bouncing" className="font-semibold">
            {T.Bouncing}
          </h2>
          <span className="text-muted-foreground tabular-nums">{bouncing.length}</span>
          {churn.length > 0 && (
            <a className="ml-auto" href="#q-churn">
              {T.ChurnLink}
            </a>
          )}
        </div>
        {bouncing.length ? (
          <Table label={T.Bouncing} heads={[...T.BounceCol]} numeric={[2, 3, 4, 5, 6]}>
            {zip(bouncing, x.bouncing, T.Bouncing).map(({ a: b, b: v }) => (
              <tr key={b.key}>
                <TaskCell t={b} l={v} />
                <td className={td}>{b.project}</td>
                {REJECT_SOURCES.map((s) => (
                  <td key={s} className={tdNum}>
                    {b.by_source[s] ?? 0}
                  </td>
                ))}
                <td className={tdNum}>{b.attempts}</td>
                <td className={td}>{T.Ago(v.last_age)}</td>
                <td className={td}>
                  {v.waste.length
                    ? v.waste.map((w, i) => (
                        <span key={i}>
                          {i > 0 && ", "}
                          <a href="#q-churn" className={chipWarn}>
                            {w}
                          </a>{" "}
                          {usd(b.waste?.[i]?.usd ?? 0)}
                        </span>
                      ))
                    : <span className="text-muted-foreground">{T.None}</span>}
                </td>
              </tr>
            ))}
          </Table>
        ) : (
          <Note>
            {T.NoBounce}
            <a href={x.board_href}>{T.SeeBoard}</a>.
          </Note>
        )}
      </section>
      <section aria-labelledby="q-sources" className={cn(PANEL, "space-y-2 p-3")}>
        <div className="flex items-baseline gap-2">
          <h2 id="q-sources" className="font-semibold">
            {T.BySource}
          </h2>
          <span className="text-muted-foreground">{T.InDays(q.rejections, q.days)}</span>
        </div>
        <Table label={T.BySource} heads={[...T.SourceCol]} numeric={[1, 2]}>
          {q.sources.map((s) => {
            const pct = s.share_pct.toFixed(0);
            return (
              <tr key={s.key}>
                <th scope="row" className={cn(td, "text-left font-medium")}>
                  {s.name}
                </th>
                <td className={tdNum}>{s.n}</td>
                <td className={tdNum}>{pct}%</td>
                <td className={td}>
                  <progress max={100} value={s.share_pct} aria-label={T.ShareOf(s.name, pct)} />
                </td>
                <td className={cn(td, "text-muted-foreground")}>{s.what}</td>
                <td className={td}>
                  {s.waste_kind ? (
                    <>
                      {s.churn_findings ? (
                        <a href="#q-churn">
                          {T.Findings(s.churn_findings)}, {usd(s.churn_usd)}
                        </a>
                      ) : (
                        <span className="text-muted-foreground">{T.None}</span>
                      )}{" "}
                      <code>{s.waste_kind}</code>
                    </>
                  ) : (
                    <span className="text-muted-foreground">{T.NoSignal}</span>
                  )}
                </td>
              </tr>
            );
          })}
          <tr className="border-t font-medium">
            <td className={td}>{T.Total}</td>
            <td className={tdNum}>{q.rejections}</td>
            <td colSpan={4} />
          </tr>
        </Table>
      </section>
      <Card title={T.Weeks(x.week_total, q.weeks.length)}>
        {x.chart ? (
          <>
            <p>
              {T.WeeksLine(x.week_peak.n, insDay(x.week_peak.day))}
              {x.range.custom && T.WeeksCustom(q.weeks.length, x.range.to)}
            </p>
            <BarSeries c={x.chart} name={T.WeeksName} />
            <Fold summary={T.WeeksTable}>
              {() => (
                <Table label={T.WeeksTable} heads={[...T.WeeksCol]} numeric={[1]}>
                  {q.weeks.map((w) => (
                    <tr key={w.day}>
                      <th scope="row" className={cn(td, "text-left font-normal")}>
                        {w.day}
                      </th>
                      <td className={tdNum}>{w.n}</td>
                    </tr>
                  ))}
                </Table>
              )}
            </Fold>
          </>
        ) : (
          <Note>
            {T.NoWeeks(x.range.custom, q.weeks.length, x.range.to)}
            {wider}
          </Note>
        )}
      </Card>
      <section aria-labelledby="q-projects" id="q-projects-card" className={cn(PANEL, "space-y-2 p-3")}>
        <div className="flex items-baseline gap-2">
          <h2 id="q-projects" className="font-semibold">
            {T.ByProject}
          </h2>
          <span className="text-muted-foreground tabular-nums">{projects.length}</span>
        </div>
        {projects.length ? (
          <>
            <Note>{T.ProjectsNote}</Note>
            <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={T.ByProject}>
              <table className="w-full text-sm" aria-label={T.ByProject}>
                <thead>
                  <tr>
                    {x.cols.map((c) => (
                      <th key={c.Key} scope="col" aria-sort={(c.Aria || undefined) as React.AriaAttributes["aria-sort"]} className={cn("px-2 py-1 text-left font-medium text-muted-foreground", c.Num && "text-right")}>
                        <a href={c.Href}>{c.Label}</a>
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {zip(projects, x.project_href, T.ByProject).map(({ a: p, b: href }) => (
                    <tr key={p.project}>
                      <td className={td}>
                        <a href={href}>{p.project}</a>
                      </td>
                      <td className={tdNum}>{p.merged}</td>
                      <td className={tdNum}>{qlPct(p.first_try_pct)}</td>
                      <td className={tdNum}>{p.rejections}</td>
                      <td className={tdNum}>{fp(p.rejections_per_merged)}</td>
                      <td className={tdNum}>{fp(p.ci_rounds_per_pr)}</td>
                      <td className={tdNum}>{qlDur(p.median_to_merge_sec)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        ) : (
          <Note>
            {T.NoProjects(x.range.period)}
            {wider}
          </Note>
        )}
      </section>
      <section aria-labelledby="q-churn" id="q-churn-card" className={cn(PANEL, "space-y-2 p-3")}>
        <div className="flex items-baseline gap-2">
          <h2 id="q-churn" className="font-semibold">
            {T.Churn}
          </h2>
          {q.waste_at && <span className="text-muted-foreground">{T.ChurnN(churn.length, x.waste_age)}</span>}
          <a className="ml-auto" href={x.spend_href}>
            {T.WasteOnSpend}
          </a>
        </div>
        {churn.length ? (
          <>
            {x.waste_stale && <p className="rounded border border-destructive p-2">{T.Stale(x.waste_age)}</p>}
            <Table label={T.Churn} heads={[...T.ChurnCol]} numeric={[2, 3]}>
              {zip(churn, x.churn, T.Churn).map(({ a: c, b: v }, i) => (
                <tr key={i}>
                  <td className={td}>
                    <span className={chipWarn}>{v.kind}</span> <code>{c.kind}</code>
                  </td>
                  {v.href ? <TaskCell t={{ task: c.subject }} l={v} /> : <td className={td}>{c.subject}</td>}
                  <td className={tdNum}>{c.count}</td>
                  <td className={tdNum}>{usd(c.usd)}</td>
                  <td className={td}>{when(c.since, tz)}</td>
                  <td className={td}>{c.hint}</td>
                </tr>
              ))}
            </Table>
          </>
        ) : (
          <Note>{q.waste_at ? T.NoChurn(x.waste_age) : T.NoReport}</Note>
        )}
      </section>
      <details>
        <summary className="cursor-pointer">{T.HowCounted}</summary>
        <ul className="list-disc space-y-1 pl-5 text-sm text-muted-foreground">
          {T.Notes.map((n) => (
            <li key={n}>{n}</li>
          ))}
        </ul>
      </details>
    </div>
  );
}
