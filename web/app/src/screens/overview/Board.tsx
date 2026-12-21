import { cn } from "@/lib/utils";
import { Tone } from "../../components/text.ts";
import { clock, dur, prNum } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { Facts } from "../task/parts.tsx";
import { derivedOf, pageOf } from "../work/common.tsx";
import { Muted } from "../work/TaskTable.tsx";
import { BoardText as T } from "./text.ts";
import { BOARD_HELD, OverviewDerived, OverviewPage, type BoardCard, type BoardColumnView, type BoardDerived, type BoardPanel } from "./types.ts";

function Cards({ cards, tz }: { cards: BoardCard[]; tz: number }) {
  return (
    <ul className="space-y-1">
      {cards.map((c, i) => (
        <li key={c.key || `${c.task}-${i}`} id={c.key ? `c-${c.key}` : undefined} className={cn("rounded border p-2 text-sm", c.on && "border-primary bg-muted")}>
          {c.href ? (
            <a href={c.href} aria-current={c.on ? "true" : undefined} className="font-medium">
              {c.title || c.task}
            </a>
          ) : (
            <span className="font-medium">{c.title || c.task}</span>
          )}
          <span className="flex flex-wrap gap-2 text-xs text-muted-foreground">
            {c.title && <code>{c.task}</code>}
            {c.age_sec ? <span>{dur(c.age_sec)}</span> : null}
            {c.at && <span>{clock(c.at, tz)}</span>}
            {c.note && (
              <span className="truncate" title={c.note}>
                {c.note}
              </span>
            )}
            {c.pr && <a href={c.pr}>{T.PR(prNum(c.pr))}</a>}
          </span>
        </li>
      ))}
    </ul>
  );
}

function Column({ c, tz }: { c: BoardColumnView; tz: number }) {
  return (
    <section aria-labelledby={`col-${c.id}`} className="min-w-56 flex-1 space-y-2 rounded-md border p-3">
      <h2 id={`col-${c.id}`} className="font-semibold">
        {c.name} <span className="tabular-nums text-muted-foreground">{c.count}</span>
      </h2>
      {c.text && <Muted>{c.text}</Muted>}
      {c.groups.map((g) => (
        <details key={g.name} open className="space-y-1">
          <summary className="cursor-pointer">
            <h3 className={cn("inline text-sm font-medium", g.bad && c.id !== BOARD_HELD && "text-destructive")}>
              {g.name} <span className="tabular-nums text-muted-foreground">{g.count}</span>
            </h3>
          </summary>
          <Cards cards={g.cards} tz={tz} />
          {g.more.length > 0 && (
            <details open={g.more_open}>
              <summary className="cursor-pointer text-sm">{T.More(g.more_n)}</summary>
              <Cards cards={g.more} tz={tz} />
              {g.count > g.listed && <Muted>{T.FirstListed(g.listed)}</Muted>}
            </details>
          )}
        </details>
      ))}
    </section>
  );
}

function Panel({ pn, x }: { pn: BoardPanel; x: NonNullable<BoardDerived["panel"]> }) {
  const run = pn.Run;
  return (
    <aside aria-label={T.TaskLabel(pn.Task)} className="w-full space-y-2 rounded-md border p-4 lg:w-96">
      <p className="flex gap-2 text-sm">
        {pn.Task && (
          <>
            <a className="underline" href={x.investigate_href}>
              {T.Investigate}
            </a>
            <a className="underline" href={x.history_href}>
              {T.FullHistory}
            </a>
          </>
        )}
        <a className="ml-auto underline" href={x.close_href}>
          {T.Close}
        </a>
      </p>
      {pn.Task ? (
        <>
          <p className="font-medium">
            <code>{pn.Task}</code> {pn.Title || <span className="text-muted-foreground">{pn.Foreign ? T.NoTitleHere : T.NoTitle}</span>}
          </p>
          {run && (
            <p>
              <b className={cn(run.StateClass === Tone.Warn && "text-amber-700 dark:text-amber-400", run.StateClass === Tone.Bad && "text-destructive")}>{run.State}</b>{" "}
              {run.More && <Muted>{run.More}</Muted>}
            </p>
          )}
          {x.pr_href && (
            <p>
              <a href={x.pr_href} rel="noreferrer">
                {T.OpenPR(prNum(x.pr_href))}
              </a>
            </p>
          )}
          {pn.Phase && (
            <>
              <h3 className="font-medium">{pn.Phase.Now ? T.CurrentPhase : T.LastPhase}</h3>
              <p>
                <b>{pn.Phase.Name}</b>
                {pn.Phase.Sec > 0 && T.For(dur(pn.Phase.Sec))}
                {x.phase_cost && `, ${x.phase_cost}`}. <Muted>{pn.Phase.Text}</Muted>
              </p>
            </>
          )}
          {pn.Steps?.length ? (
            <>
              <h3 className="font-medium">{T.LatestSteps}</h3>
              <ul className="space-y-1 text-sm">
                {pn.Steps.map((s, i) => (
                  <li key={i} className={cn(s.Bad && "text-destructive")}>
                    <code>{s.Clock}</code> {s.Text}
                    {s.Times > 1 && <Muted> {T.Times(s.Times)}</Muted>}
                  </li>
                ))}
              </ul>
              <Muted>
                {x.earlier ? (
                  <>
                    {T.EarlierIn(x.earlier)}
                    <a href={x.investigate_href}>{T.Investigate}</a>
                    {T.EarlierTail}
                  </>
                ) : (
                  <a href={x.investigate_href}>{T.OpenTimeline}</a>
                )}
              </Muted>
            </>
          ) : null}
          {run?.Facts?.length ? <Facts rows={run.Facts.map((f) => [f.Label, f.Text])} /> : null}
        </>
      ) : (
        <>
          <p className="font-medium">{T.NotFound}</p>
          <Muted>{T.NotFoundHelp}</Muted>
        </>
      )}
    </aside>
  );
}

/** /board (board.html): the lanes with cards folded by cause, the empty stages and the task panel. */
export function Board({ env }: ScreenProps) {
  const x = derivedOf<BoardDerived>(env, OverviewDerived.Board);
  const pn = pageOf<BoardPanel>(env, OverviewPage.Panel) ?? undefined;
  if (!x) return null;
  const tz = env.tz_offset_min;
  return (
    <div className="flex flex-col gap-4 lg:flex-row">
      <div className="min-w-0 flex-1 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p>{x.line}</p>
          <a className="underline" href={x.toggle_href}>
            {x.all ? T.FoldEmpty : T.ShowAll}
          </a>
        </div>
        <div className="flex gap-3 overflow-x-auto" tabIndex={0} role="region" aria-label={T.Board}>
          {x.columns.map((c) => (
            <Column key={c.id} c={c} tz={tz} />
          ))}
        </div>
        {x.empty.length > 0 && (
          <details>
            <summary className="cursor-pointer">{T.EmptyStages(x.empty.length)}</summary>
            <div className="flex flex-wrap gap-3">
              {x.empty.map((c) => (
                <div key={c.id}>
                  <h2 id={`col-${c.id}`} className="font-semibold">
                    {c.name} <span className="text-muted-foreground">0</span>
                  </h2>
                  <Muted>{c.text}</Muted>
                </div>
              ))}
            </div>
          </details>
        )}
        <Muted>{T.Help}</Muted>
      </div>
      {pn && x.panel && <Panel pn={pn} x={x.panel} />}
    </div>
  );
}
