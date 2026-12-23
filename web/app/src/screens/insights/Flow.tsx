import { IdChip } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { BarSeries } from "../../components/charts/Charts.tsx";
import { dur, when } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { Card, Fold, Table, td, tdNum } from "../task/parts.tsx";
import { derivedOf, pageOf, zip } from "../work/common.tsx";
import { FlowText as T } from "./text.ts";
import { FAIL_PREFIX, InsightsDerived, InsightsPage, MERGED, type FlowDerived, type FlowHistory, type FlowPage, type FlowTask, type Links } from "./types.ts";
import { Ctl } from "@/lib/controls";

const warn = "text-amber-700 dark:text-amber-400";

export function Note({ children }: { children: React.ReactNode }) {
  return <p className="text-sm text-muted-foreground">{children}</p>;
}

export function TaskCell({ t, l }: { t: { task: string }; l: Links }) {
  return (
    <td className={td}>
      <IdChip id={t.task} href={l.href} />
      <a className="ml-2 text-xs" href={l.investigate_href}>
        {T.Investigate}
      </a>
    </td>
  );
}

function Wider({ href, n }: { href: string; n: number }) {
  return href ? (
    <>
      . <a href={href}>{T.ShowWider(n)}</a>
    </>
  ) : null;
}

function outcomeClass(o: string) {
  return o === MERGED ? "text-green-700 dark:text-green-400" : o.startsWith(FAIL_PREFIX) ? "text-destructive" : "";
}

function Paging({ h }: { h: FlowHistory }) {
  return (
    <nav aria-label={T.Pages} className="flex items-center gap-3 text-sm">
      <p>{T.PageLine(h.First, h.Last, h.Total, h.Page, h.Pages)}</p>
      {h.Prev && (
        <a rel="prev" href={h.Prev}>
          {T.Prev}
        </a>
      )}
      {h.Next && (
        <a rel="next" href={h.Next}>
          {T.Next}
        </a>
      )}
    </nav>
  );
}

function Timing({ x, h, wider }: { x: FlowDerived; h: FlowHistory; wider: number }) {
  const tasks = h.Tasks ?? [];
  return (
    <section id="flow-timing" aria-labelledby="flow-timing-h" className={cn(PANEL, "space-y-3 p-3")}>
      <div className="flex items-baseline gap-2">
        <h2 id="flow-timing-h" className="font-semibold">
          {T.Timing}
        </h2>
        {h.Total > 0 && <span className="text-muted-foreground tabular-nums">{h.Total}</span>}
      </div>
      <form method="get" action="/flow" className="flex flex-wrap items-end gap-3 text-sm">
        {h.fields.filter((k) => k.V).map((k) => (
          <input key={k.K} type="hidden" name={k.K} value={k.V} />
        ))}
        <label className="flex flex-col">
          {T.Status}
          <select name="status" defaultValue={h.Status} className="rounded border bg-background px-2 py-1">
            {T.StatusOpts.map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </select>
        </label>
        <label className="flex flex-col">
          {T.Stage}
          <select name="stage" defaultValue={h.Stage} className="rounded border bg-background px-2 py-1">
            <option value="">{T.AllStages}</option>
            {h.stages.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>
        </label>
        <button type="submit" className={Ctl.Button}>
          {T.Apply}
        </button>
      </form>
      <Note>{h.exceptions ? T.Exceptions : T.Latest(x.range.period)}</Note>
      {tasks.length ? (
        <>
          <Paging h={h} />
          <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={T.Timing}>
            <table className="w-full text-sm" aria-label={T.Timing}>
              <thead>
                <tr>
                  {h.cols.map((c) => (
                    <th key={c.Key} scope="col" aria-sort={(c.Aria || undefined) as React.AriaAttributes["aria-sort"]} className={cn("px-2 py-1 text-left font-medium text-muted-foreground", c.Num && "text-right")}>
                      <a href={c.Href}>{c.Label}</a>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {zip(tasks, h.rows, T.Timing).map(({ a: t, b: l }) => (
                  <tr key={t.key}>
                    <TaskCell t={t} l={l} />
                    <td className={td}>{t.machine}</td>
                    <td className={cn(td, outcomeClass(t.outcome))}>{t.outcome}</td>
                    {h.stages.map((s) => (
                      <td key={s} className={tdNum}>
                        {dur(t.seconds[s] ?? 0)}
                      </td>
                    ))}
                    <td className={tdNum}>{dur(t.total_sec)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Paging h={h} />
        </>
      ) : (
        <p>
          {T.NoMatch}
          <a href={h.reset_href}>{T.ShowAll}</a>
          {h.wider_href && (
            <>
              , or <a href={h.wider_href}>{T.OrWider(wider)}</a>
            </>
          )}
          .
        </p>
      )}
    </section>
  );
}

function Exceptions({ id, title, rows, links, heads, cells, allHref, allText, shownAll, tail, empty }: { id: string; title: string; rows: FlowTask[]; links: Links[]; heads: string[]; cells: (t: FlowTask) => React.ReactNode; allHref: string; allText: string; shownAll: boolean; tail?: string; empty?: React.ReactNode }) {
  return (
    <section id={id} aria-labelledby={`${id}-h`} className={cn(PANEL, "space-y-2 p-3")}>
      <div className="flex items-baseline gap-2">
        <h2 id={`${id}-h`} className="font-semibold">
          {title}
        </h2>
        <span className="text-muted-foreground tabular-nums">{rows.length}</span>
      </div>
      {empty}
      {links.length > 0 && (
        <Table label={title} heads={heads} numeric={[1]}>
          {zip(rows.slice(0, links.length), links, title).map(({ a: t, b: l }) => (
            <tr key={t.key}>
              <TaskCell t={t} l={l} />
              {cells(t)}
            </tr>
          ))}
        </Table>
      )}
      {!shownAll && (
        <p>
          <a href={allHref}>{allText}</a>
          {tail}
        </p>
      )}
    </section>
  );
}

/** /flow (flow.html): stuck and long-working runs, stage time, merged per day; the timing view's paged history. */
export function Flow({ env }: ScreenProps) {
  const f = pageOf<FlowPage>(env, InsightsPage.Flow);
  const x = derivedOf<FlowDerived>(env, InsightsDerived.Flow);
  if (!f || !x) return null;
  const tz = env.tz_offset_min;
  const stuck = f.stuck ?? [];
  const long = f.long_working ?? [];
  const tasks = f.tasks ?? [];
  const wider = x.range.wider;
  const guard = Object.entries(f.guard_blocks ?? {});
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p>{x.timing ? T.TimingLede : T.Lede(stuck.length, f.merged, x.range.period)}</p>
        <a className="rounded border px-3 py-1 text-sm" href={x.toggle_href}>
          {x.timing ? T.Overview : T.Timing}
        </a>
      </div>
      {x.timing && x.history ? (
        <Timing x={x} h={x.history} wider={wider} />
      ) : (
        <>
          {(f.banners ?? []).map((b) => (
            <p key={b} className="rounded border border-amber-500 p-2">
              {b}
            </p>
          ))}
          <Exceptions
            id="flow-stuck"
            title={T.Stuck}
            rows={stuck}
            links={x.stuck}
            heads={[...T.StuckCol]}
            cells={(t) => (
              <>
                <td className={cn(tdNum, warn)}>{dur(t.age_sec ?? 0)}</td>
                <td className={td}>{t.stage}</td>
                <td className={td}>{t.machine}</td>
                <td className={td}>{t.project}</td>
                <td className={td}>{when(t.since ?? "", tz)}</td>
              </>
            )}
            allHref={x.stuck_all_href}
            allText={T.StuckAll(stuck.length)}
            shownAll={stuck.length <= x.stuck_shown}
            tail={T.StuckAllTail}
            empty={
              <>
                <Note>
                  {T.Limits(f.stuck_after)}
                  <a href="#flow-measured">{T.HowMeasured}</a>.
                </Note>
                {!stuck.length && (
                  <Note>
                    {T.NoStuck(f.stuck_after)}
                    <a href={x.board_href}>{T.SeeBoard}</a>.
                  </Note>
                )}
              </>
            }
          />
          {long.length > 0 && (
            <Exceptions
              id="flow-long"
              title={T.Long}
              rows={long}
              links={x.long}
              heads={[...T.LongCol]}
              cells={(t) => (
                <>
                  <td className={td}>{t.machine}</td>
                  <td className={td}>{t.project}</td>
                  <td className={cn(tdNum, (t.long_pct ?? 0) >= 100 && warn)}>{dur(t.working_sec ?? 0)}</td>
                  <td className={tdNum}>{dur(t.limit_sec ?? 0)}</td>
                  <td className={tdNum}>{t.long_pct}%</td>
                </>
              )}
              allHref={x.long_all_href}
              allText={T.LongAll(long.length)}
              shownAll={long.length <= x.long_shown}
              empty={<Note>{T.LongNote}</Note>}
            />
          )}
          <Card id="flow-stages" title={T.Stages}>
            {tasks.length ? (
              <>
                <Note>{T.StagesNote(tasks.length, x.range.period)}</Note>
                <Table label={T.Stages} heads={[...T.StagesCol]} numeric={[1]}>
                  {x.stage_totals.map((s) => (
                    <tr key={s.Name}>
                      <th scope="row" className={cn(td, "text-left font-medium")}>
                        {s.Name}
                      </th>
                      <td className={tdNum}>{dur(s.Seconds)}</td>
                    </tr>
                  ))}
                </Table>
              </>
            ) : (
              <Note>
                {T.NoTask}
                <Wider href={x.wider_href} n={wider} />.
              </Note>
            )}
          </Card>
          <Card id="flow-merged" title={T.Merged(f.merged, f.days)}>
            {f.merged && x.chart ? (
              <>
                <p>{T.MergedLine(f.merged, x.range.period, x.peak.n, x.peak.day)}</p>
                <BarSeries c={x.chart} name={T.MergedName} />
                {x.chart.note && <Note>{x.chart.note}</Note>}
                <Fold summary={T.MergedTable}>
                  {() => (
                    <Table label={T.MergedTable} heads={[...T.MergedCol]} numeric={[1]}>
                      {f.merged_per_day.map((d) => (
                        <tr key={d.day}>
                          <th scope="row" className={cn(td, "text-left font-normal")}>
                            {d.day}
                          </th>
                          <td className={tdNum}>{d.n}</td>
                        </tr>
                      ))}
                    </Table>
                  )}
                </Fold>
              </>
            ) : (
              <Note>
                {T.NoMerged}
                <Wider href={x.wider_href} n={wider} />.
              </Note>
            )}
          </Card>
        </>
      )}
      <details id="flow-measured" className="space-y-2">
        <summary className="cursor-pointer">{T.HowMeasured}</summary>
        {T.Measured.map((m) => (
          <Note key={m}>{m}</Note>
        ))}
        <Note>{T.LimitsNote(f.stuck_after)}</Note>
        <h3 className="font-medium">{T.Guard(f.days)}</h3>
        <p>{guard.length ? guard.map(([k, n]) => `${k}: ${n} `) : <span className="text-muted-foreground">{T.NoGuard}</span>}</p>
      </details>
    </div>
  );
}
