import { DataTable, type Column } from "../../components/DataTable.tsx";
import type { ScreenProps } from "../registry.ts";
import { WorkText } from "./text.ts";
import { derivedOf, pageOf } from "./common.tsx";
import { WorkDerived, WorkPage, type GoalLine, type ProjectDerived } from "./types.ts";

interface Row {
  g: GoalLine;
  i: number;
}

/** /project?p= (drill.html, project part): the project's goals with counts, cost, rounds and machines. */
export function Project({ env }: ScreenProps) {
  const lines = pageOf<GoalLine[] | null>(env, WorkPage.Lines) ?? [];
  const d = derivedOf<ProjectDerived>(env, WorkDerived.Project);
  if (!d) return null;
  const c = WorkText.PCol;
  const n = (key: keyof GoalLine & string, label: string): Column<Row> => ({ key, label, numeric: true, cell: ({ g }) => g[key] as number });
  const columns: Column<Row>[] = [
    { key: c.Goal, label: c.Goal, cell: ({ g, i }) => <a href={d.href[i]}>{g.goal || WorkText.NoGoalName}</a> },
    { key: c.Title, label: c.Title, cell: ({ g }) => g.title },
    n("tasks", c.Tasks),
    n("merged", c.Merged),
    n("active", c.Active),
    n("failed", c.Failed),
    { key: c.Cost, label: c.Cost, numeric: true, cell: ({ i }) => d.cost[i] },
    n("rounds", c.Rounds),
    { key: c.Machines, label: c.Machines, cell: ({ i }) => d.machines[i] },
  ];
  return (
    <section aria-labelledby="project-goals-h" className="space-y-2">
      <h2 id="project-goals-h" className="font-semibold">
        {WorkText.ProjectGoals}
      </h2>
      <DataTable
        caption={WorkText.ProjectGoalsTable}
        columns={columns}
        groups={[{ rows: lines.map((g, i) => ({ g, i })) }]}
        rowKey={({ g, i }) => `${g.goal}-${i}`}
        empty={<p className="text-muted-foreground">{WorkText.NoTasks}</p>}
      />
    </section>
  );
}
