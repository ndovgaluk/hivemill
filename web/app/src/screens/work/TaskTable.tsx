import type { ReactNode } from "react";

import { DataTable, type Column, type SortDirName } from "../../components/DataTable.tsx";
import { IdChip, StateBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { ago, dur, when } from "../../lib/format.ts";
import { cn } from "@/lib/utils";
import { WorkText } from "./text.ts";
import { zip } from "./common.tsx";
import { WorkDerived, type Cell, type RowExtra, type TableDerived, type TaskRow, type TasksTable } from "./types.ts";

/** Steps anchor of a task's history view (work.html: #steps). */
const STEPS_ANCHOR = "#steps";

interface Row {
  r: TaskRow;
  x: RowExtra;
}

export interface Clock {
  now: string;
  tz: number;
}

/** A span in a server tone, or the text alone (work.html's <span class="muted|warn">). */
export function Toned({ cell }: { cell: Cell }) {
  return cell.tone ? <span className={cn(cell.tone === Tone.Muted && "text-muted-foreground", cell.tone === Tone.Warn && "text-amber-700 dark:text-amber-400")}>{cell.text}</span> : <>{cell.text}</>;
}

export function Muted({ children }: { children: ReactNode }) {
  return <span className="text-muted-foreground">{children}</span>;
}

/** An "N ago" time with the full time as its title. */
export function Ago({ ts, clock }: { ts?: string; clock: Clock }) {
  if (!ts) return null;
  return <span title={when(ts, clock.tz)}>{WorkText.Ago(ago(ts, clock.now))}</span>;
}

/** The cells after State, in upstream's column order (obs_tasks.go taskTableCols); the server's heads give labels and sort links. */
function cells(t: TasksTable, clock: Clock): ((row: Row) => ReactNode)[] {
  return [
    ({ r, x }) => <IdChip id={r.task} href={x.href ? (t.Investigate ? x.investigate_href : x.href) : undefined} />,
    ({ r, x }) => (
      <>
        {r.title || <Muted>{r.key ? WorkText.NoTitleHere : WorkText.NoTitle}</Muted>}
        {r.note && <Muted> · {r.note}</Muted>}{" "}
        <span className="block text-xs">
          {x.href ? (
            <>
              <a href={(x.history_href || x.href) + STEPS_ANCHOR}>{WorkText.PromptsActions}</a> · <a href={x.investigate_href}>{WorkText.Investigate}</a>
            </>
          ) : (
            <Muted>{WorkText.NotStarted}</Muted>
          )}
        </span>
      </>
    ),
    ({ r, x }) => (r.goal ? <IdChip id={r.goal} href={x.goal_href} /> : <Muted>{WorkText.None}</Muted>),
    ({ r }) => r.project || WorkText.None,
    ({ r }) => r.machine || <Muted>{WorkText.NotPlaced}</Muted>,
    ({ r, x }) =>
      r.pr ? (
        <a href={r.pr} rel="noreferrer">
          #{x.pr_num}
        </a>
      ) : null,
    ({ r }) => (r.key ? r.rounds : null),
    ({ x }) => <Toned cell={x.cost} />,
    ({ x }) => <Toned cell={x.tokens} />,
    ({ r }) => (r.wall_sec ? dur(r.wall_sec) : r.key ? <Muted>{WorkText.Open}</Muted> : null),
    ({ r }) => <Ago ts={r.updated} clock={clock} />,
  ];
}

/** work-task-table: a header row per state, the server's sort links and order, upstream's cells. */
export function TaskTable({ t, d, clock }: { t: TasksTable; d: TableDerived; clock: Clock }) {
  const fill = cells(t, clock);
  const columns: Column<Row>[] = [
    { key: WorkText.State, label: WorkText.State, cell: ({ x }) => <StateBadge tone={x.tone}>{x.state_label}</StateBadge> },
    ...(t.Heads ?? []).map((h, i) => ({
      key: h.Label,
      label: h.Label,
      numeric: h.Num,
      sortHref: h.Href,
      sorted: (h.Sort || undefined) as SortDirName | undefined,
      cell: fill[i] ?? (() => null),
    })),
  ];
  const groups = (t.Groups ?? []).map((g, gi) => ({
    label: (
      <>
        {g.State.Label} <Muted>{WorkText.GroupShown(g.N, g.Rows?.length ?? 0)}</Muted>
      </>
    ),
    rows: zip(g.Rows ?? [], d.groups[gi], WorkDerived.Table).map(({ a, b }) => ({ r: a, x: b })),
  }));
  return (
    <div className="space-y-2">
      {d.pending && <p className="text-sm text-muted-foreground">{WorkText.UsagePending}</p>}
      <DataTable caption={t.Label} columns={columns} groups={groups} rowKey={({ r }) => r.key || r.task} />
    </div>
  );
}

/** work-task-more: how many rows show, the server's next-page link and the columns' meaning. */
export function TaskMore({ t }: { t: TasksTable }) {
  return (
    <p className="text-sm text-muted-foreground">
      {WorkText.MoreNote(t.Shown, t.Total)}{" "}
      {t.More && (
        <>
          <a href={t.More}>{WorkText.ShowMore(t.MoreN)}</a>{" "}
        </>
      )}
      {WorkText.MoreTail}
    </p>
  );
}

