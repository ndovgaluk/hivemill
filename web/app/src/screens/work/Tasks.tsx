import { useId } from "react";

import { Choice, DateRange, submitGet } from "../../components/Filters.tsx";
import { FilterField, FilterText } from "../../components/text.ts";
import { Button, Input } from "@/ui";
import type { ScreenProps } from "../registry.ts";
import { WorkText, TaskField } from "./text.ts";
import { TaskMore, TaskTable } from "./TaskTable.tsx";
import { EmptyBox, StatusChips, clockOf, derivedOf, pageOf } from "./common.tsx";
import { WorkDerived, WorkPage, type TableDerived, type TasksPage } from "./types.ts";
import { cn } from "@/lib/utils";
import { Ctl } from "@/lib/controls";

const TASKS_ACTION = "/tasks";
const SORT_UPDATED = "updated";

function lede(p: TasksPage): string {
  if (p.Investigate) return WorkText.LedeInvestigate;
  const head = p.Sort === SORT_UPDATED ? (p.Desc ? WorkText.LedeLatest : WorkText.LedeOldest) : WorkText.LedeGrouped;
  return `${head} ${WorkText.LedeTail}`;
}

/** /tasks (work.html work-tasks): status chips, search, the filters popover and the grouped table. */
export function Tasks({ env }: ScreenProps) {
  const id = useId();
  const p = pageOf<TasksPage>(env, WorkPage.Tasks);
  const d = derivedOf<TableDerived>(env, WorkDerived.Table);
  const f = env.derived.filters;
  if (!p || !d) return null;
  const pg = env.page as { Projects?: string[] | null; Machines?: string[] | null; Harnesses?: string[] | null; PFilter?: string; F?: { machine?: string; harness?: string } };
  const fid = (n: string) => `${id}-${n}`;
  return (
    <div className="space-y-3">
      {(p.Any || p.Filtered) && <p className="text-muted-foreground max-w-prose">{lede(p)}</p>}
      {!p.Any ? (
        <EmptyBox title={WorkText.NoTask} body={WorkText.NoTaskBody} />
      ) : (
        <>
          <div className="flex flex-wrap items-end gap-3">
            <StatusChips chips={p.Chips} label={WorkText.StatusChips} />
            <form method="get" action={TASKS_ACTION} role="search" aria-label={WorkText.SearchTasks} onSubmit={submitGet(TASKS_ACTION)} className="flex items-end gap-2">
              {p.Search?.map((h, i) => <input key={`${h.K}-${i}`} type="hidden" name={h.K} value={h.V} />)}
              <label htmlFor={fid(TaskField.Query)} className="flex flex-col gap-1 text-sm">
                {WorkText.Search}
                <Input id={fid(TaskField.Query)} type="search" name={TaskField.Query} defaultValue={p.Query} placeholder={WorkText.SearchHint} className="h-8 w-56" />
              </label>
              <Button type="submit" size="sm">
                {WorkText.Search}
              </Button>
            </form>
            <details className="text-sm">
              <summary className={cn(Ctl.Disclosure, "-mx-2 inline-block")}>
                {WorkText.Filters} <span className={p.FilterN ? "font-semibold" : "text-muted-foreground"}>{WorkText.FiltersOn(p.FilterN)}</span>
              </summary>
              <form method="get" action={TASKS_ACTION} onSubmit={submitGet(TASKS_ACTION)} aria-label={WorkText.Filters} className="mt-2 flex flex-wrap items-end gap-3">
                {p.Popover?.map((h, i) => <input key={`${h.K}-${i}`} type="hidden" name={h.K} value={h.V} />)}
                {f && <DateRange f={f} id={id} />}
                <Choice id={fid(TaskField.Project)} name={TaskField.Project} label={WorkText.Project} all={WorkText.AllProjects} options={pg.Projects ?? null} value={pg.PFilter ?? ""} />
                <Choice id={fid(TaskField.Goal)} name={TaskField.Goal} label={WorkText.Goal} all={WorkText.AllGoals} options={p.Goals} value={p.Goal} />
                <Choice id={fid(TaskField.Machine)} name={FilterField.Machine} label={FilterText.Machine} all={FilterText.AllMachines} options={pg.Machines ?? null} value={pg.F?.machine ?? ""} />
                <Choice id={fid(TaskField.Harness)} name={FilterField.Harness} label={FilterText.Harness} all={FilterText.AllHarnesses} options={pg.Harnesses ?? null} value={pg.F?.harness ?? ""} />
                <p className="flex items-center gap-2">
                  {p.Filtered && <a href={p.Clear}>{WorkText.ClearAll}</a>}
                  <Button type="submit" size="sm">
                    {WorkText.ApplyFilters}
                  </Button>
                </p>
              </form>
            </details>
          </div>
          {p.Total ? (
            <section aria-labelledby={fid("h")} className="space-y-2">
              <h2 id={fid("h")} className="font-semibold">
                {p.Investigate ? WorkText.RunsToInvestigate : WorkText.Tasks} <span className="text-muted-foreground tabular-nums">{p.Total}</span>
              </h2>
              <TaskTable t={p} d={d} clock={clockOf(env)} />
              <TaskMore t={p} />
            </section>
          ) : (
            <p role="status">
              {WorkText.NoMatch(p.Query)} <a href={p.Clear}>{WorkText.ClearFilters}</a>
              {WorkText.ClearTail}
            </p>
          )}
        </>
      )}
    </div>
  );
}
