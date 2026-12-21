import { cn } from "@/lib/utils";
import type { ScreenProps } from "../registry.ts";
import { Table, td } from "../task/parts.tsx";
import { pageOf } from "../work/common.tsx";
import { LimitsText as T } from "./text.ts";
import { OverviewPage, type LimitsPage } from "./types.ts";

/** /limits (limits.html): every setting by group with its value, default, current reading and the command to change it. */
export function Limits({ env }: ScreenProps) {
  const l = pageOf<LimitsPage>(env, OverviewPage.Limits);
  if (!l) return null;
  const groups = l.groups ?? [];
  return (
    <div className="space-y-4">
      <p>
        {T.Intro}
        <a href={T.SettingsHref}>{T.Settings}</a>.
      </p>
      <nav aria-label={T.Groups} className="flex flex-wrap gap-3 text-sm">
        <span className="text-muted-foreground">{T.JumpTo}</span>
        {groups.map((g) => (
          <a key={g.id} href={`#lim-${g.id}`}>
            {g.name}
            {g.changed > 0 && <span className="ml-1 text-muted-foreground">{T.Changed(g.changed)}</span>}
          </a>
        ))}
      </nav>
      {groups.map((g) => {
        const rows = g.limits ?? [];
        return (
          <section key={g.id} aria-labelledby={`lim-${g.id}`} className="space-y-2">
            <h2 id={`lim-${g.id}`} className="font-semibold">
              {g.name} <span className="text-sm font-normal text-muted-foreground">{T.Count(rows.length, g.changed)}</span>
            </h2>
            <Table label={T.Table(g.name)} heads={[...T.Col]}>
              {rows.map((s) => (
                <tr key={s.key}>
                  <th scope="row" className={cn(td, "text-left font-medium")}>
                    {s.name}
                    {s.help && <span className="block text-xs font-normal text-muted-foreground">{s.help}</span>}
                  </th>
                  <td className={td}>
                    {s.value}
                    {s.changed && <span className="ml-1 rounded bg-primary/15 px-1 text-xs text-primary">{T.ChangedMark}</span>}
                  </td>
                  <td className={td}>{s.default}</td>
                  <td className={td}>
                    {s.pct ? <progress max={100} value={s.pct} aria-label={T.Share(s.name)} className="mr-1 align-middle" /> : null}
                    {s.now}
                    {s.near && <span className="text-amber-700 dark:text-amber-400"> {s.near}</span>}
                  </td>
                  <td className={td}>
                    <code className="break-all">{s.cmd}</code>
                  </td>
                </tr>
              ))}
            </Table>
          </section>
        );
      })}
    </div>
  );
}
