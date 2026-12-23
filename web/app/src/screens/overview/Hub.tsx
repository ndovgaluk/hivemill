import { IdChip } from "../../components/pieces.tsx";
import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { Tone } from "../../components/text.ts";
import { dur } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { td, tdNum } from "../task/parts.tsx";
import { derivedOf, pageOf, zip } from "../work/common.tsx";
import { Muted } from "../work/TaskTable.tsx";
import { HubText as T } from "./text.ts";
import { HubOpen, HubState, OverviewDerived, OverviewPage, type HubDerived, type HubPage } from "./types.ts";

const toneClass: Record<string, string> = { [Tone.Warn]: "text-amber-700 dark:text-amber-400", [Tone.Bad]: "text-destructive" };

/** /all (hub.html): what needs the owner over every factory, then one row per factory. Works in hub-only mode. */
export function Hub({ env }: ScreenProps) {
  const h = pageOf<HubPage>(env, OverviewPage.Hub);
  const x = derivedOf<HubDerived>(env, OverviewDerived.Hub);
  if (!h || !x) return null;
  const rows = h.Rows ?? [];
  const needs = h.Needs ?? [];
  return (
    <div className="space-y-3">
      <p>
        {T.Summary(h.NeedsCount, rows.length)}
        {h.Unidentified > 0 && T.Unidentified(h.Unidentified)}
        {x.left_out && <span className={toneClass[Tone.Warn]}>{T.LeftOut(x.left_out)}</span>} <a href="#factories">{T.Factories}</a>
      </p>
      <h2 id="needs" className="font-semibold">
        {T.NeedsYou}
      </h2>
      {needs.length ? (
        <>
          <ul aria-label={T.Attention} className="space-y-2">
            {zip(needs, x.needs, T.Attention).map(({ a: n, b: v }, i) => (
              <li key={i} className={cn(PANEL, "flex flex-wrap items-start gap-3 p-3")}>
                <div className="flex w-40 flex-col text-sm">
                  <b>{n.Factory}</b>
                  <span className={toneClass[v.tone]}>
                    {n.kind}
                    {n.age_sec ? ` · ${dur(n.age_sec)}` : ""}
                  </span>
                  {n.DataNote && <span className="text-muted-foreground">{T.Data(n.DataNote)}</span>}
                </div>
                <div className="min-w-0 flex-1">
                  {(n.task || n.title) && (
                    <p>
                      {n.task && <IdChip id={n.task} href={n.key ? v.task_href : undefined} />}
                      {n.title && ` ${n.title}`}
                    </p>
                  )}
                  <p className="whitespace-pre-wrap">{n.text}</p>
                  {n.Cut && <Muted>{T.Cut(v.open === HubOpen.Question ? HubOpen.Question : HubOpen.Task)}</Muted>}
                </div>
                <div className="flex gap-2 text-sm">
                  <a href={v.href}>
                    {T.Open(v.open)}
                  </a>
                  {v.pr_href && (
                    <a href={v.pr_href} rel="noreferrer">
                      {T.OpenPR}
                    </a>
                  )}
                </div>
              </li>
            ))}
          </ul>
          <Muted>{T.NeedsNote}</Muted>
        </>
      ) : (
        <Muted>
          {T.NoNeeds} <a href="#factories">{T.CheckEach}</a>.
        </Muted>
      )}
      <h2 id="factories" className="font-semibold">
        {T.Factories}
      </h2>
      <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={T.Factories}>
        <table className="w-full text-sm" aria-label={T.Factories}>
          <thead>
            <tr>
              {T.Col.map((c, i) => (
                <th key={c} scope="col" className={cn("px-2 py-1 text-left font-medium text-muted-foreground", i >= 2 && i <= 6 && "text-right", (i === 8 || i === 9 || i === 10) && "text-right")}>
                  {c}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.length ? (
              zip(rows, x.rows, T.Factories).map(({ a: r, b: v }, i) => {
                const s = r.summary;
                if (!s)
                  return (
                    <tr key={i}>
                      <td className={td}>{r.Label}</td>
                      <td colSpan={12} className={cn(td, "text-destructive")}>
                        {r.Note}
                      </td>
                    </tr>
                  );
                return (
                  <tr key={i} className={cn(r.State && "text-muted-foreground")}>
                    <td className={td}>
                      <a href={v.Home}>{r.Label}</a>
                      {r.self && <Muted> {T.ThisOne}</Muted>}
                    </td>
                    <td className={td}>
                      {r.State === HubState.Fresh ? r.Note : <span className={r.State === HubState.Stale ? toneClass[Tone.Warn] : toneClass[Tone.Bad]}>{r.Note}</span>}
                      {r.aliases?.length ? (
                        <details>
                          <summary className="cursor-pointer">{T.Addresses(r.aliases.length)}</summary>
                          <ul>
                            {r.aliases.map((a, j) => (
                              <li key={a.url}>
                                <a href={v.Aliases[j]}>{a.url}</a> <span>{a.note}</span>
                              </li>
                            ))}
                          </ul>
                        </details>
                      ) : null}
                    </td>
                    <td className={tdNum}>{s.counts.working}</td>
                    <td className={tdNum}>{s.counts.ci}</td>
                    <td className={tdNum}>{s.counts.merge}</td>
                    <td className={tdNum}>{s.counts.held}</td>
                    <td className={tdNum}>{s.needs_you_count ? <a href={v.Home}>{s.needs_you_count}</a> : 0}</td>
                    <td className={td}>
                      {s.planner.lost_since ? <span className={toneClass[Tone.Bad]}>{T.Lost}</span> : s.planner.on ? T.On : <span className={toneClass[Tone.Warn]}>{T.Off}</span>}
                      {v.Woke && <Muted>{T.Woke(v.Woke)}</Muted>}
                    </td>
                    <td className={tdNum}>
                      <a href={v.Flow}>{s.merged.today}</a>
                    </td>
                    <td className={tdNum}>
                      <a href={v.Spend}>{v.Today}</a>
                    </td>
                    <td className={tdNum}>{v.Week}</td>
                    <td className={td}>
                      {v.NoCap ? <Muted>{T.NoCap}</Muted> : null}
                      {v.Budget}
                    </td>
                    <td className={td}>
                      <a href={v.Machines}>{s.machines?.length ?? 0}</a>
                      {r.Down > 0 && (
                        <>
                          , <span className={toneClass[Tone.Bad]}>{T.Down(r.Down)}</span>
                        </>
                      )}
                    </td>
                  </tr>
                );
              })
            ) : (
              <tr>
                <td colSpan={13} className={cn(td, "text-muted-foreground")}>
                  {T.NoFactory}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <Muted>{T.Footer}</Muted>
    </div>
  );
}
