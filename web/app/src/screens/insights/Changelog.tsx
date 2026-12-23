import { IdChip } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { TsrChips, tsrOf } from "../../components/TsrChip.tsx";
import { Spark } from "../../components/charts/Charts.tsx";
import type { ScreenProps } from "../registry.ts";
import { derivedOf, EmptyBox, pageOf, zip } from "../work/common.tsx";
import { Muted } from "../work/TaskTable.tsx";
import { td, tdNum } from "../task/parts.tsx";
import { ChangeText as T } from "./text.ts";
import { ChangeBy, InsightsDerived, InsightsPage, type ChangelogDerived, type ChangelogPage } from "./types.ts";
import { Ctl } from "@/lib/controls";

const chip = Ctl.Pill;
const on = Ctl.PillOn;

/** /changelog (changelog.html): what shipped, the goal chips and the merged PRs by day or by goal. */
export function Changelog({ env }: ScreenProps) {
  const c = pageOf<ChangelogPage>(env, InsightsPage.Changes);
  const x = derivedOf<ChangelogDerived>(env, InsightsDerived.Changelog);
  if (!c || !x) return null;
  const pf = pageOf<string>(env, InsightsPage.PFilter) ?? "";
  const byDate = c.group === ChangeBy.Date;
  const goals = c.goals ?? [];
  const groups = c.groups ?? [];
  const wider = x.range.wider;
  const cols = T.Col(byDate);
  return (
    <div className="space-y-3">
      <p>{T.Lede(x.range.period, pf)}</p>
      <section id="cl-figures" aria-labelledby="cl-figures-h" className={cn(PANEL, "space-y-2 p-3")}>
        <div className="flex items-baseline gap-2">
          <h2 id="cl-figures-h" className="font-semibold">
            {T.Figures}
          </h2>
          <span className="text-muted-foreground">{T.Days(c.days)}</span>
        </div>
        <dl className="grid gap-3 md:grid-cols-3">
          <div>
            <dt className="text-xs text-muted-foreground">{T.Merged}</dt>
            <dd>
              <span className="text-lg font-semibold tabular-nums">{c.total}</span>{" "}
              <Muted>{x.peak_day.n ? T.Trend(x.trend, c.days) + (x.peak_day.n > 1 ? T.Busiest(x.peak_label, x.peak_day.n) : T.OnePerDay) : T.NoneIn(c.days)}</Muted>
              <Spark values={c.per_day.map((d) => d.n)} days={c.per_day.map((d) => d.day)} label={x.spark_label} />
            </dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">{T.Cost}</dt>
            <dd>
              <span className="text-lg font-semibold">{x.cost}</span> <Muted>{c.total ? T.PerPR(x.per_pr) : T.NothingMerged}</Muted>
            </dd>
          </div>
          <div>
            <dt className="text-xs text-muted-foreground">{T.Goals}</dt>
            <dd>
              <span className="text-lg font-semibold tabular-nums">{goals.length}</span> <Muted>{T.InDays(c.days)}</Muted>
            </dd>
          </div>
        </dl>
      </section>
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span role="group" aria-label={T.GroupBy} className="flex gap-1">
          <a href={x.by_date.href} aria-current={x.by_date.current ? "true" : undefined} className={cn(chip, x.by_date.current && on)}>
            {T.ByDate}
          </a>
          <a href={x.by_goal.href} aria-current={x.by_goal.current ? "true" : undefined} className={cn(chip, x.by_goal.current && on)}>
            {T.ByGoal}
          </a>
        </span>
        {goals.length > 0 && (
          <>
            <span className="text-muted-foreground" id="cl-goal">
              {T.Goal}
            </span>
            <a href={x.all_goals.href} aria-describedby="cl-goal" aria-current={x.all_goals.current ? "true" : undefined} className={cn(chip, x.all_goals.current && on)}>
              {T.AllGoals}
            </a>
            {zip(goals, x.goals, T.Goal).map(({ a: g, b: v }) => (
              <a key={g.id} href={v.href} aria-describedby="cl-goal" aria-current={v.current ? "true" : undefined} className={cn(chip, v.current && on)}>
                {g.id} <span className="tabular-nums">{g.n}</span>
              </a>
            ))}
          </>
        )}
      </div>
      {x.bad_goal ? (
        <div className="space-y-1">
          <EmptyBox title={T.BadGoal(x.bad_goal)} body={T.BadGoalText(x.bad_goal, x.range.period, pf)} />
          <a href={x.all_goals.href}>{T.EveryGoal}</a>
        </div>
      ) : !groups.length ? (
        <div className="space-y-1">
          <EmptyBox title={T.Nothing} body={T.NothingText(x.range.period, pf)} />
          {x.wider_href && <a href={x.wider_href}>{T.ShowWider(wider)}</a>}
        </div>
      ) : (
        <section aria-labelledby="cl-shipped" className={cn(PANEL, "space-y-2 p-3")}>
          <div className="flex items-baseline gap-2">
            <h2 id="cl-shipped" className="font-semibold">
              {T.Shipped(!byDate)}
            </h2>
            <span className="text-muted-foreground">
              {c.total}
              {c.goal && T.InGoal(c.goal)}
            </span>
            {c.goal && <a href={x.goal_href}>{T.GoalLink(c.goal)}</a>}
          </div>
          <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={T.Table}>
            <table className="w-full text-sm" aria-label={T.Table}>
              <thead>
                <tr>
                  {cols.map((h, i) => (
                    <th key={h} scope="col" className={cn("px-2 py-1 text-left font-medium text-muted-foreground", i === cols.length - 1 && "text-right")}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              {zip(groups, x.entries, T.Table).map(({ a: g, b: rows }, i) => (
                <tbody key={g.id}>
                  <tr>
                    <th scope="rowgroup" colSpan={cols.length} id={`cl-${i}`} className="px-2 pt-3 text-left font-semibold">
                      {g.head}
                      {g.sub && `: ${g.sub}`} <span className="font-normal text-muted-foreground">{T.GroupN(g.entries.length, x.group_cost[i] ?? "")}</span>
                    </th>
                  </tr>
                  {zip(g.entries, rows, T.Table).map(({ a: e, b: v }) => (
                    <tr key={e.key}>
                      <td className={td}>{v.when}</td>
                      <td className={td}>
                        <IdChip id={e.task} href={v.href} />
                        <TsrChips tsr={tsrOf(env)} task={e.task} />
                        <a className="ml-2 text-xs" href={v.investigate_href}>
                          {T.Investigate}
                        </a>
                      </td>
                      <td className={td}>{e.title ? e.title : <Muted>{v.foreign ? T.TitleOn(e.machine) : T.NoTitle}</Muted>}</td>
                      {byDate && <td className={td}>{e.goal ? <IdChip id={e.goal} href={v.goal_href} /> : <Muted>{T.None}</Muted>}</td>}
                      <td className={td}>{e.project}</td>
                      <td className={td}>{v.pr_href ? <a href={v.pr_href}>#{v.pr_n}</a> : <Muted>{T.None}</Muted>}</td>
                      <td className={tdNum}>{v.cost}</td>
                    </tr>
                  ))}
                </tbody>
              ))}
            </table>
          </div>
        </section>
      )}
      {x.more_href && (
        <p>
          <a href={x.more_href}>{T.More(x.more_n)}</a> <Muted>{T.Shown(c.shown, c.total)}</Muted>
        </p>
      )}
    </div>
  );
}
