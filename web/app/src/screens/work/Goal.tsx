import { PANEL } from "@/components/panel";
import { PriceLine, priceOf } from "@/components/PriceLine";
import { FLOW_SECTION_ID, FlowSection } from "../flow/FlowPage.tsx";
import { STORY_RUN_DERIVED, StoryRunText, runStateWord, type StoryRun } from "../../flow/storyRun.ts";
import { Scope } from "../../flow/constants.ts";
import { DataTable, type Column } from "../../components/DataTable.tsx";
import { IdChip, StateBadge } from "../../components/pieces.tsx";
import { Tone, TsrText } from "../../components/text.ts";
import { TsrChip, TsrChips, tsrLinks, tsrOf, type TsrDerived } from "../../components/TsrChip.tsx";
import { TsrPanel, useFloatWide } from "../../components/tsrPanel/TsrPanel.tsx";
import { controlOf, GoalControls, HoldBadge } from "../../components/Control.tsx";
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

/** The goal's Taskosaur card: its story, each linked child with the state of its Hivemill task; nothing when unlinked. */
function TsrCard({ g, t, tsr }: { g: GoalPage; t: TableDerived; tsr: TsrDerived }) {
  const story = tsrLinks(tsr, g.id);
  const kids = (g.Table.Groups ?? []).flatMap((grp, gi) =>
    (grp.Rows ?? []).flatMap((r, ri) => tsrLinks(tsr, undefined, r.task).map((ref) => ({ ref, task: r.task, extra: t.groups[gi]?.[ri] }))),
  );
  if (!story.length && !kids.length) return null;
  return (
    <section aria-labelledby="goal-tsr" className={cn(PANEL, "p-3 space-y-2")}>
      <h2 id="goal-tsr" className="font-semibold">
        {TsrText.Card}
      </h2>
      {story.length > 0 && (
        <p className="text-sm">
          {TsrText.Story}{" "}
          {story.map((r) => (
            <TsrChip key={r.key} k={r.key} webUrl={tsr.web_url} />
          ))}
        </p>
      )}
      <h3 className="text-sm font-medium">{TsrText.Children}</h3>
      {kids.length ? (
        <ul className="space-y-1 text-sm">
          {kids.map(({ ref, task, extra }) => (
            <li key={`${ref.key}-${task}`} className="flex flex-wrap items-center gap-2">
              <TsrChip k={ref.key} webUrl={tsr.web_url} />
              <IdChip id={task} />
              {extra && <StateBadge tone={extra.tone}>{extra.state_label}</StateBadge>}
            </li>
          ))}
        </ul>
      ) : (
        <Muted>{TsrText.NoChildren}</Muted>
      )}
      {!tsr.web_url && <p className="text-sm text-muted-foreground">{TsrText.NoAddress}</p>}
      <p className="text-xs text-muted-foreground">{TsrText.Rounds}</p>
    </section>
  );
}

/** HM-146: the goal's story run (derived.story_run), shown only when the goal is one; the run itself is in the flow below. */
function StoryRunCard({ run, webUrl }: { run: StoryRun; webUrl?: string }) {
  return (
    <section aria-labelledby="goal-story-run" className={cn(PANEL, "p-3 space-y-1")}>
      <h2 id="goal-story-run" className="font-semibold">
        {StoryRunText.Title} <TsrChip k={run.story} webUrl={webUrl} />
      </h2>
      <p className="flex flex-wrap gap-3 text-sm">
        <span>{StoryRunText.Workflow(run.workflow)}</span>
        <span>{StoryRunText.Ci(run.ci, run.ci_text)}</span>
        <span>
          {StoryRunText.State} <StateBadge>{runStateWord(run.state)}</StateBadge>
        </span>
        <span>{StoryRunText.Reviewed(run.reviewed, run.children)}</span>
        <span>{StoryRunText.Incidents(run.open_incidents)}</span>
        <a href={`#${FLOW_SECTION_ID}`}>
          {StoryRunText.ToFlow}
        </a>
      </p>
    </section>
  );
}

/** /goal?g= (work.html work-goal): the state sentence, stats, what blocks it, intent, criteria, tasks and placement. */
export function Goal({ env }: ScreenProps) {
  const [rootRef, wide] = useFloatWide();
  const g = pageOf<GoalPage>(env, WorkPage.Goal);
  const x = derivedOf<GoalDerived>(env, WorkDerived.Goal);
  const t = derivedOf<TableDerived>(env, WorkDerived.Table);
  if (!g || !x || !t) return null;
  const clock = clockOf(env);
  const tsr = tsrOf(env);
  const storyRun = env.derived[STORY_RUN_DERIVED] as StoryRun | undefined;
  const blockCols: Column<GoalBlock>[] = [
    { key: WorkText.BlockKind, label: WorkText.BlockKind, cell: (b) => <StateBadge tone={b.Kind === WorkText.BlockedKind ? Tone.None : Tone.You}>{b.Kind}</StateBadge> },
    {
      key: WorkText.BlockTask,
      label: WorkText.BlockTask,
      cell: (b) => (b.Task ? <IdChip id={b.Task} href={b.Href || undefined} /> : <Muted>{WorkText.TheGoal}</Muted>),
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
        c.Met ? <StateBadge tone={Tone.Ok}>{WorkText.CritMetWord}</StateBadge> : <StateBadge tone={Tone.None}>{c.Tagged ? WorkText.CritOpenWord : WorkText.CritNoTask}</StateBadge>,
    },
    { key: WorkText.CritTasks, label: WorkText.CritTasks, cell: (c) => <span className="inline-flex flex-wrap gap-1">{(c.Tasks ?? []).map((t) => <IdChip key={t} id={t} />)}</span> },
  ];
  const blocking = g.Blocking ?? [];
  return (
    <div ref={rootRef} className="space-y-3">
      <section aria-label={WorkText.GoalLabel} className={cn("relative space-y-2", wide && "pr-80")}>
        {wide && (
          // HM-160: anchored at the right end of the head; folded it covers nothing, opened it drops down over the page
          <div className="absolute top-0 right-0 z-30 h-0 w-75">
            <TsrPanel goal={g.id} signed={env.signed} linked={tsrLinks(tsr, g.id).length} floating foldedByDefault />
          </div>
        )}
        <p className="text-lg">
          <IdChip id={g.id} /> {g.title || <Muted>{WorkText.NoTitleHere}</Muted>} <HoldBadge hold={controlOf(env).holds[g.id]} />
          {tsrLinks(tsr, g.id).length > 0 && (
            <span className="ml-2 text-sm text-muted-foreground">
              {TsrText.Label} <TsrChips tsr={tsr} goal={g.id} />
            </span>
          )}
        </p>
        <p>
          <b className={cn(x.head_tone === Tone.Warn && "text-amber-700 dark:text-amber-400")}>{x.head_word}.</b> {WorkText.HeadCounts(g)}
        </p>
        <p className="flex flex-wrap gap-3 text-sm">
          <a href={g.TasksHref}>
            {WorkText.OpenInTasks}
          </a>
          {g.ProjectHref && (
            <span>
              {WorkText.ProjectWord} <a href={g.ProjectHref}>{g.project}</a>
            </span>
          )}
          <span>
            {WorkText.StateWord} <StateBadge tone={x.tone}>{x.state_label}</StateBadge>
          </span>
          {x.has_prio && <span>{WorkText.PriorityWord(g.priority ?? 0)}</span>}
          {g.Created && <span>{WorkText.Filed(when(g.Created, clock.tz))}</span>}
          {g.last && <span>{WorkText.LastActivity(ago(g.last, clock.now))}</span>}
        </p>
        {!g.Known && <p className="text-muted-foreground">{WorkText.Foreign}</p>}
        {g.Known && <GoalControls env={env} goal={g.id} status={g.status} />}
      </section>
      {!wide && <TsrPanel goal={g.id} signed={env.signed} linked={tsrLinks(tsr, g.id).length} floating={false} />}
      <PriceLine price={priceOf(env)} />
      {storyRun && <StoryRunCard run={storyRun} webUrl={tsr.web_url} />}
      <FlowSection scope={Scope.Goal} id={g.id} />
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
      <TsrCard g={g} t={t} tsr={tsr} />
      <Panel id="goal-block" title={WorkText.Blocks} n={blocking.length}>
        {blocking.length ? (
          <DataTable caption={WorkText.BlocksTable} columns={blockCols} groups={[{ rows: blocking }]} rowKey={(b) => `${b.Kind}-${b.Task}-${b.Since}`} />
        ) : (
          <p role="status">{WorkText.NothingBlocks}</p>
        )}
      </Panel>
      {g.Intent?.length ? (
        <section aria-labelledby="goal-intent" className={cn(PANEL, "p-3 space-y-2")}>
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
          <a className="text-sm" href={g.TasksHref}>
            {WorkText.FilterInTasks}
          </a>
        }
      >
        {g.Table.Total ? <TaskTable t={g.Table} d={t} clock={clock} /> : <p role="status">{WorkText.NoGoalTask}</p>}
      </Panel>
      {g.Table.Total > 0 && <TaskMore t={g.Table} />}
      <section aria-labelledby="goal-place" className={cn(PANEL, "p-3")}>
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
