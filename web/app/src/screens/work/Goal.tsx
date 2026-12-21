import { DataTable, type Column } from "../../components/DataTable.tsx";
import { StatusBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { ago, when } from "../../lib/format.ts";
import { cn } from "@/lib/utils";
import type { ScreenProps } from "../registry.ts";
import { WorkText } from "./text.ts";
import { Muted, TaskMore, TaskTable } from "./TaskTable.tsx";
import { Panel, clockOf, derivedOf, pageOf } from "./common.tsx";
import { WorkDerived, WorkPage, type GoalBlock, type GoalCount, type GoalCrit, type GoalDerived, type GoalPage, type TableDerived } from "./types.ts";

function Stat({ k, v, sub, tone }: { k: string; v: React.ReactNode; sub?: React.ReactNode; tone?: string }) {
  return (
    <div className={cn("rounded-md border p-3", tone === Tone.Bad && "border-destructive")}>
      <div className="text-xs text-muted-foreground">{k}</div>
      <div className="text-lg font-semibold tabular-nums">{v}</div>
      {sub && <div className="text-xs text-muted-foreground">{sub}</div>}
    </div>
  );
}

function Counts({ xs, none }: { xs: GoalCount[] | null; none: string }) {
  if (!xs?.length) return <Muted>{none}</Muted>;
  return <>{xs.map((m) => WorkText.CountTasks(m.Name, m.N)).join(", ")}</>;
}

/** /goal?g= (work.html work-goal): the state sentence, stats, what blocks it, intent, criteria, tasks and placement. */
export function Goal({ env }: ScreenProps) {
  const g = pageOf<GoalPage>(env, WorkPage.Goal);
  const x = derivedOf<GoalDerived>(env, WorkDerived.Goal);
  const t = derivedOf<TableDerived>(env, WorkDerived.Table);
  if (!g || !x || !t) return null;
  const clock = clockOf(env);
  const blockCols: Column<GoalBlock>[] = [
    { key: WorkText.BlockKind, label: WorkText.BlockKind, cell: (b) => <StatusBadge tone={b.Kind === WorkText.BlockedKind ? Tone.None : Tone.You}>{b.Kind}</StatusBadge> },
    {
      key: WorkText.BlockTask,
      label: WorkText.BlockTask,
      cell: (b) => (b.Href ? <a href={b.Href}>{b.Task}</a> : b.Task ? <code>{b.Task}</code> : <Muted>{WorkText.TheGoal}</Muted>),
    },
    {
      key: WorkText.BlockWhat,
      label: WorkText.BlockWhat,
      cell: (b) => (
        <>
          {b.Text}
          {b.InvestigateHref && (
            <span className="block text-xs">
              <a href={b.InvestigateHref}>{WorkText.Investigate}</a>
            </span>
          )}
        </>
      ),
    },
    { key: WorkText.BlockSince, label: WorkText.BlockSince, numeric: true, cell: (b) => (b.Since ? WorkText.Ago(ago(b.Since, clock.now)) : null) },
  ];
  const critCols: Column<GoalCrit>[] = [
    { key: WorkText.CritCol, label: WorkText.CritCol, cell: (c) => <code>{WorkText.CritN(c.N)}</code> },
    { key: WorkText.CritWhat, label: WorkText.CritWhat, cell: (c) => c.Text },
    {
      key: WorkText.CritState,
      label: WorkText.CritState,
      cell: (c) =>
        c.Met ? <StatusBadge tone={Tone.Ok}>{WorkText.CritMetWord}</StatusBadge> : <StatusBadge tone={Tone.None}>{c.Tagged ? WorkText.CritOpenWord : WorkText.CritNoTask}</StatusBadge>,
    },
    { key: WorkText.CritTasks, label: WorkText.CritTasks, cell: (c) => (c.Tasks ?? []).join(", ") },
  ];
  const blocking = g.Blocking ?? [];
  return (
    <div className="space-y-4">
      <section aria-label={WorkText.GoalLabel} className="space-y-2">
        <p className="text-lg">
          <code>{g.id}</code> {g.title || <Muted>{WorkText.NoTitleHere}</Muted>}
        </p>
        <p>
          <b className={cn(x.head_tone === Tone.Warn && "text-amber-700 dark:text-amber-400")}>{x.head_word}.</b> {WorkText.HeadCounts(g)}
        </p>
        <p className="flex flex-wrap gap-3 text-sm">
          <a className="underline" href={g.TasksHref}>
            {WorkText.OpenInTasks}
          </a>
          {g.ProjectHref && (
            <span>
              {WorkText.ProjectWord} <a href={g.ProjectHref}>{g.project}</a>
            </span>
          )}
          <span>{WorkText.StateWord(x.state_label)}</span>
          {x.has_prio && <span>{WorkText.PriorityWord(g.priority ?? 0)}</span>}
          {g.Created && <span>{WorkText.Filed(when(g.Created, clock.tz))}</span>}
          {g.last && <span>{WorkText.LastActivity(ago(g.last, clock.now))}</span>}
        </p>
        {!g.Known && <p className="text-muted-foreground">{WorkText.Foreign}</p>}
      </section>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3 lg:grid-cols-6">
        <Stat
          k={WorkText.StatMerged}
          v={WorkText.StatMergedV(g.merged, g.tasks)}
          sub={g.tasks ? <progress max={g.tasks} value={g.merged} aria-hidden="true" /> : undefined}
        />
        <Stat k={WorkText.StatNeeds} v={g.needs_you} sub={g.needs_you ? WorkText.StatNeedsSee : WorkText.StatNeedsNone} />
        <Stat k={WorkText.StatActive} v={g.active} sub={WorkText.StatQueued(g.queued)} />
        <Stat k={WorkText.StatFailed} v={g.failed} tone={g.failed ? Tone.Bad : undefined} />
        <Stat k={WorkText.StatCost} v={x.cost} sub={WorkText.StatTokens(x.tokens)} />
        <Stat k={WorkText.StatMedian} v={g.Median || WorkText.None} sub={WorkText.StatTimed(g.Timed)} />
      </div>
      <p className="text-sm text-muted-foreground">{WorkText.StatsNote}</p>
      <Panel id="goal-block" title={WorkText.Blocks} n={blocking.length}>
        {blocking.length ? (
          <DataTable caption={WorkText.BlocksTable} columns={blockCols} groups={[{ rows: blocking }]} rowKey={(b) => `${b.Kind}-${b.Task}-${b.Since}`} />
        ) : (
          <p role="status">{WorkText.NothingBlocks}</p>
        )}
      </Panel>
      {g.Intent?.length ? (
        <section aria-labelledby="goal-intent" className="rounded-md border p-4 space-y-2">
          <h2 id="goal-intent" className="font-semibold">
            {WorkText.Intent}
          </h2>
          {g.Intent.map((s, i) => (
            <p key={i}>{s}</p>
          ))}
        </section>
      ) : null}
      {g.Criteria?.length ? (
        <Panel id="goal-crit" title={WorkText.Criteria} n={WorkText.CritMet(g.criteria_met, g.criteria)}>
          <DataTable caption={WorkText.CriteriaTable} columns={critCols} groups={[{ rows: g.Criteria }]} rowKey={(c) => String(c.N)} />
        </Panel>
      ) : (
        g.Known && <p className="text-muted-foreground">{WorkText.NoCriteria}</p>
      )}
      <Panel
        id="goal-tasks"
        title={WorkText.Tasks}
        n={g.tasks}
        extra={
          <a className="underline text-sm" href={g.TasksHref}>
            {WorkText.FilterInTasks}
          </a>
        }
      >
        {g.Table.Total ? <TaskTable t={g.Table} d={t} clock={clock} /> : <p role="status">{WorkText.NoGoalTask}</p>}
      </Panel>
      {g.Table.Total > 0 && <TaskMore t={g.Table} />}
      <section aria-labelledby="goal-place" className="rounded-md border p-4">
        <h2 id="goal-place" className="font-semibold">
          {WorkText.Place}
        </h2>
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
          <dt>{WorkText.Machines}</dt>
          <dd>
            <Counts xs={g.Machines} none={WorkText.NoMachine} />
          </dd>
          <dt>{WorkText.Teams}</dt>
          <dd>
            <Counts xs={g.Teams} none={WorkText.NoTeam} />
          </dd>
        </dl>
      </section>
    </div>
  );
}
