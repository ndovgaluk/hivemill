import { DataTable, type Column } from "../../components/DataTable.tsx";
import { StatusBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { Badge } from "@/ui";
import type { ScreenProps } from "../registry.ts";
import { Goal } from "./Goal.tsx";
import { WorkText } from "./text.ts";
import { Ago, Muted, type Clock } from "./TaskTable.tsx";
import { EmptyBox, Panel, StatusChips, clockOf, derivedOf, pageOf, zip } from "./common.tsx";
import { WorkDerived, WorkPage, type GoalExtra, type GoalPage, type GoalRow, type GoalsDerived, type GoalsPage } from "./types.ts";

const SHOW_NEEDS = "needs";

interface Row {
  g: GoalRow;
  x: GoalExtra;
}

/** work-goal-table: one row per goal, upstream's columns. */
export function GoalTable({ goals, extras, clock }: { goals: GoalRow[]; extras: GoalExtra[]; clock: Clock }) {
  const columns: Column<Row>[] = [
    { key: WorkText.ColGoal, label: WorkText.ColGoal, cell: ({ g, x }) => <a href={x.href}>{g.id}</a> },
    {
      key: WorkText.ColTitle,
      label: WorkText.ColTitle,
      cell: ({ g, x }) => (
        <>
          {g.title || <Muted>{WorkText.NoTitleHere}</Muted>}
          {x.has_prio && <Badge className="ml-1">{WorkText.Priority(g.priority ?? 0)}</Badge>}
        </>
      ),
    },
    { key: WorkText.ColState, label: WorkText.ColState, cell: ({ x }) => <StatusBadge tone={x.tone}>{x.state_label}</StatusBadge> },
    {
      key: WorkText.ColProgress,
      label: WorkText.ColProgress,
      cell: ({ g }) =>
        g.tasks ? (
          <>
            <progress max={g.tasks} value={g.merged} aria-hidden="true" className="mr-1 align-middle" />
            {WorkText.Progress(g.merged, g.tasks)}
          </>
        ) : (
          <Muted>{WorkText.NoTaskYet}</Muted>
        ),
    },
    {
      key: WorkText.ColActive,
      label: WorkText.ColActive,
      numeric: true,
      cell: ({ g }) => (
        <>
          {g.active}
          {g.queued > 0 && <Muted> {WorkText.Queued(g.queued)}</Muted>}
        </>
      ),
    },
    { key: WorkText.ColFailed, label: WorkText.ColFailed, numeric: true, cell: ({ g }) => (g.failed ? <span className="text-destructive">{g.failed}</span> : 0) },
    {
      key: WorkText.ColCriteria,
      label: WorkText.ColCriteria,
      cell: ({ g, x }) =>
        g.criteria ? (x.tagged ? WorkText.CritMet(g.criteria_met, g.criteria) : WorkText.CritUntagged(g.criteria)) : <Muted>{WorkText.None}</Muted>,
    },
    { key: WorkText.ColNeeds, label: WorkText.ColNeeds, cell: ({ g }) => (g.needs_you ? <StatusBadge tone={Tone.You}>{WorkText.NeedsYou(g.needs_you)}</StatusBadge> : null) },
    { key: WorkText.ColCost, label: WorkText.ColCost, numeric: true, cell: ({ x }) => x.cost_text },
    { key: WorkText.ColLast, label: WorkText.ColLast, numeric: true, cell: ({ g }) => <Ago ts={g.last} clock={clock} /> },
  ];
  return <DataTable caption={WorkText.GoalsTable} columns={columns} groups={[{ rows: zip(goals, extras, WorkDerived.Goals).map(({ a, b }) => ({ g: a, x: b })) }]} rowKey={({ g }) => g.id} />;
}

/** /goals (work-goals), and /goal (work-goal) which shares its kind. */
export function Goals({ env }: ScreenProps) {
  const one = pageOf<GoalPage>(env, WorkPage.Goal);
  if (one) return <Goal env={env} />;
  const p = pageOf<GoalsPage>(env, WorkPage.Goals);
  const d = derivedOf<GoalsDerived>(env, WorkDerived.Goals);
  if (!p || !d) return null;
  const clock = clockOf(env);
  const pg = env.page as { PFilter?: string; F?: { machine?: string; harness?: string }; RangeOn?: boolean };
  const lede = p.Any || p.Show || pg.PFilter || pg.F?.machine || pg.F?.harness || pg.RangeOn;
  const open = p.Open ?? [];
  const done = p.Done ?? [];
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        {lede && <p className="text-muted-foreground max-w-prose">{WorkText.GoalsLede}</p>}
        <a className="underline" href={p.TasksHref}>
          {WorkText.AllTasks}
        </a>
      </div>
      {!p.Any ? (
        <EmptyBox title={WorkText.NoGoal} body={WorkText.NoGoalBody} />
      ) : (
        <>
          <StatusChips chips={p.Chips} label={WorkText.GoalChips} />
          {p.ShowOpen && (
            <Panel id="goals-open" title={WorkText.OpenGoals} n={open.length}>
              {open.length ? (
                <GoalTable goals={open} extras={d.open} clock={clock} />
              ) : (
                <p role="status">
                  {p.Show === SHOW_NEEDS ? WorkText.NoOpenNeeds : WorkText.NoOpen}
                  {WorkText.OpenTail}
                  {p.Chips?.[0] && <a href={p.Chips[0].Href}>{WorkText.ShowEveryGoal}</a>}
                </p>
              )}
            </Panel>
          )}
          {p.ShowDone && (
            <Panel id="goals-done" title={WorkText.DoneGoals} n={done.length}>
              {done.length ? <GoalTable goals={done} extras={d.done} clock={clock} /> : <p role="status">{WorkText.NoDone}</p>}
            </Panel>
          )}
          <p className="text-sm text-muted-foreground">{WorkText.GoalsNote}</p>
        </>
      )}
    </div>
  );
}
