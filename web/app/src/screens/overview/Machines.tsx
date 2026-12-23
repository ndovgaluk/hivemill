import { PANEL } from "@/components/panel";
import { cn } from "@/lib/utils";
import { IdChip, StateBadge } from "../../components/pieces.tsx";
import { PoolCard, poolOf } from "../../components/PoolCard.tsx";
import { Tone } from "../../components/text.ts";
import type { ScreenProps } from "../registry.ts";
import { Table, td, tdNum } from "../task/parts.tsx";
import { derivedOf } from "../work/common.tsx";
import { Muted } from "../work/TaskTable.tsx";
import { MachText as T } from "./text.ts";
import { MeterKind, OverviewDerived, type MachineMeter, type MachinesDerived } from "./types.ts";
import { Ctl } from "@/lib/controls";

function Meter({ m }: { m: MachineMeter }) {
  const n = (s: string) => (s === "" ? undefined : Number(s));
  return (
    <div className="grid grid-cols-[7rem_1fr] items-center gap-x-2 text-sm">
      <span>{m.Label}</span>
      {m.Kind === MeterKind.Meter ? (
        <meter min={0} max={n(m.Max)} value={n(m.Value)} low={n(m.Low)} high={n(m.High)} optimum={n(m.Optimum)} aria-label={m.Aria} className="w-full" />
      ) : m.Kind === MeterKind.Bar ? (
        <progress max={n(m.Max)} value={n(m.Value)} aria-label={m.Aria} className="w-full" />
      ) : (
        <span />
      )}
      <span className="col-start-2">
        {m.Text}
        {m.Word && (
          <>
            {" · "}
            <b className={cn(m.Tone === Tone.Warn && "text-amber-700 dark:text-amber-400", m.Tone === Tone.Bad && "text-destructive")}>{m.Word}</b>
          </>
        )}
      </span>
      <span className="col-start-2 text-xs text-muted-foreground">{m.Sub}</span>
    </div>
  );
}

/** /machines (machines.html): capacity, the spawn gate, a card per machine and the agents table. */
export function Machines({ env }: ScreenProps) {
  const v = derivedOf<MachinesDerived>(env, OverviewDerived.Machines);
  if (!v) return null;
  const warn = !!v.ReadyWarn;
  const H = v.Solo ? "h2" : "h3";
  return (
    <div className="space-y-3">
      <p className="text-muted-foreground">{T.Lede}</p>
      {v.ReadyWarn && (
        <p role="status" className="rounded border border-destructive p-2">
          {T.Warning(v.ReadyWarn)}
        </p>
      )}
      <dl aria-label={T.Capacity} className="grid gap-3 md:grid-cols-4">
        {(
          [
            [T.Slots, v.Slots, T.SlotsSub, false],
            [T.InUse, v.InUse, T.InUseSub, false],
            [T.Free, v.Free, T.Of(v.Slots), warn],
            [T.Ready, v.ready_text, <a key="a" href="#agents">{T.ReadySub}</a>, warn],
          ] as const
        ).map(([k, val, sub, w]) => (
          <div key={k} className={cn("rounded-md border p-3", w && "border-amber-500")}>
            <dt className="text-xs text-muted-foreground">{k}</dt>
            <dd className="text-lg font-semibold tabular-nums">{val}</dd>
            <dd className="text-xs text-muted-foreground">{sub}</dd>
          </div>
        ))}
      </dl>
      <section aria-labelledby="gate-h" className={cn(PANEL, "p-3 space-y-2")}>
        <div className="flex items-center gap-2">
          <h2 id="gate-h" className="font-semibold">
            {T.Gate}
          </h2>
          <StateBadge tone={v.Gate.Open ? Tone.Ok : Tone.Bad}>{v.Gate.Open ? T.Open : T.Closed}</StateBadge>
        </div>
        <p>{v.Gate.Sentence}</p>
        {v.Gate.Note && <Muted>{v.Gate.Note}</Muted>}
        <Table label={T.Checks} heads={[...T.CCol]} numeric={[1]}>
          {(v.Gate.Checks ?? []).map((c) => (
            <tr key={c.Name}>
              <th scope="row" className={cn(td, "text-left font-medium")}>
                {c.Name}
                {c.Help && <span className="block text-xs font-normal text-muted-foreground">{c.Help}</span>}
              </th>
              <td className={tdNum}>{c.Now}</td>
              <td className={td}>{c.Limit || T.Dash}</td>
              <td className={td}>
                <StateBadge tone={c.Tone}>{c.Word}</StateBadge>
              </td>
            </tr>
          ))}
        </Table>
      </section>
      <PoolCard pool={poolOf(env)} />
      {!v.Solo && (
        <h2 className="font-semibold">
          {T.Machines} <span className="text-muted-foreground">{v.Cards?.length ?? 0}</span>
        </h2>
      )}
      <div className={cn("grid gap-3", !v.Solo && "md:grid-cols-2")}>
        {(v.Cards ?? []).map((c) => (
          <section key={c.ID} aria-labelledby={`${c.ID}-h`} className={cn("rounded-md border p-4 space-y-2", c.Down && "border-destructive")}>
            <div className="flex flex-wrap items-center gap-2">
              <H id={`${c.ID}-h`} className="font-semibold">
                {c.Title}
                {c.Alias && <span className="ml-1 text-muted-foreground">{c.Name}</span>}
              </H>
              <StateBadge tone="">{c.Role}</StateBadge>
              <StateBadge tone={c.StateTone}>{c.State}</StateBadge>
            </div>
            <p className="flex flex-wrap gap-2 text-sm text-muted-foreground">
              <span>
                {c.Seen}
                {c.Stale && <span className="text-amber-700 dark:text-amber-400">, {T.Stale}</span>}
              </span>
              {(c.Tags ?? []).map((t) => (
                <span key={t} className="rounded border px-1">
                  {t}
                </span>
              ))}
            </p>
            {c.NoReading && <Muted>{c.NoReading}</Muted>}
            <div className="space-y-2">
              {(c.Meters ?? []).map((m) => (
                <Meter key={m.Label} m={m} />
              ))}
            </div>
            <p className="text-xs text-muted-foreground">{T.RunningHere}</p>
            {c.Running?.length ? (
              <ul className="text-sm">
                {c.Running.map((r) => (
                  <li key={r.Task}>
                    <IdChip id={r.Task} href={r.Href || undefined} />
                    {r.InvestigateHref && (
                      <>
                        {" "}
                        <a href={r.InvestigateHref} aria-label={T.InvestigateTask(r.Task)}>
                          {T.Investigate}
                        </a>
                      </>
                    )}
                  </li>
                ))}
              </ul>
            ) : (
              <Muted>{T.NoneHere}</Muted>
            )}
          </section>
        ))}
      </div>
      {v.Solo ? <Muted>{T.SoloNote(v.AnySeen)}</Muted> : !v.AnySeen && <Muted>{T.NoneSeen}</Muted>}
      <section id="agents" aria-labelledby="agents-h" className={cn(PANEL, "p-3 space-y-2")}>
        <div className="flex items-baseline gap-2">
          <h2 id="agents-h" className="font-semibold">
            {T.Agents}
          </h2>
          <Muted>{T.Live(v.Agents.Live)}</Muted>
        </div>
        <nav aria-label={T.AgentsShown} className="flex flex-wrap gap-2 text-sm">
          {(v.Agents.Chips ?? []).map((c) => (
            <a key={c.Label} href={c.Href} aria-current={c.Current ? "true" : undefined} className={cn(Ctl.Pill, c.Current && Ctl.PillOn)}>
              {c.Label} {c.N}
            </a>
          ))}
        </nav>
        {v.Agents.Unread && <p className="text-destructive">{v.Agents.Unread}</p>}
        {v.Agents.Rows?.length ? (
          <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={T.Agents}>
            <table className="w-full text-sm" aria-label={T.Agents}>
              <thead>
                <tr>
                  {(v.Agents.Heads ?? []).map((h) => (
                    <th key={h.Label} scope="col" aria-sort={(h.Sort || undefined) as React.AriaAttributes["aria-sort"]} className={cn("px-2 py-1 text-left font-medium text-muted-foreground", h.Num && "text-right")}>
                      {h.Href ? <a href={h.Href}>{h.Label}</a> : h.Label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {v.Agents.Rows.map((r, i) => (
                  <tr key={i}>
                    <td className={td}>{r.Href ? <a href={r.Href}>{r.Name}</a> : <code>{r.Name}</code>}</td>
                    <td className={td}>{r.Role}</td>
                    <td className={td}>
                      <code>{r.Model}</code>
                    </td>
                    <td className={td}>{r.Machine}</td>
                    <td className={td}>
                      <StateBadge tone={r.Tone}>{r.State}</StateBadge>
                    </td>
                    <td className={tdNum}>{r.Elapsed}</td>
                    <td className={td}>
                      {r.Activity}
                      {r.InvestigateHref && (
                        <a className="block text-xs" href={r.InvestigateHref}>
                          {T.Investigate}
                        </a>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <p>
            {v.Agents.Empty} <a href={v.Agents.EmptyHref}>{v.Agents.EmptyLink}</a>
          </p>
        )}
        <Muted>{T.AgentsNote}</Muted>
      </section>
      <Muted>{T.Footer}</Muted>
    </div>
  );
}
