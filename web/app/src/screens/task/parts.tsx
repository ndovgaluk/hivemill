import { PANEL } from "@/components/panel";
import { useState, type ReactNode } from "react";

import { cn } from "@/lib/utils";
import { StateBadge } from "../../components/pieces.tsx";
import { Tone } from "../../components/text.ts";
import { HoldActs, TextAnswer } from "../../lib/acts.tsx";
import { short, when } from "../../lib/format.ts";
import { zip } from "../work/common.tsx";
import { Muted } from "../work/TaskTable.tsx";
import { TaskText } from "./text.ts";
import type { EventView, ObsEvent, OriginEvidence, TaskActions } from "./types.ts";
import { SignInNote } from "../../components/SignInNote.tsx";

/** A <details> whose body mounts only once opened: a long run's prompts and tool results stay out of the DOM until read. */
export function Fold({ summary, open = false, className, id, children }: { summary: ReactNode; open?: boolean; className?: string; id?: string; children: () => ReactNode }) {
  const [shown, setShown] = useState(open);
  return (
    <details id={id} open={open} className={className} onToggle={(e) => e.currentTarget.open && setShown(true)}>
      <summary className="cursor-pointer">{summary}</summary>
      {shown && children()}
    </details>
  );
}

/** drill.html's card: a section with its heading. */
export function Card({ id, title, children }: { id?: string; title: string; children: ReactNode }) {
  const h = `${id ?? title}-h`;
  return (
    <section id={id} aria-labelledby={h} className={cn(PANEL, "p-3 space-y-3")}>
      <h3 id={h} className="font-semibold">
        {title}
      </h3>
      {children}
    </section>
  );
}

export function Facts({ rows }: { rows: [string, ReactNode][] }) {
  return (
    <dl className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm">
      {rows.map(([k, v]) => (
        <div key={k} className="contents">
          <dt className="text-muted-foreground">{k}</dt>
          <dd>{v}</dd>
        </div>
      ))}
    </dl>
  );
}

export function Pre({ children }: { children: ReactNode }) {
  return <pre className="max-h-96 overflow-auto whitespace-pre-wrap break-words rounded bg-muted p-2 text-xs">{children}</pre>;
}

/** A plain table with a scrolling region (drill.html's .scroll tables). */
export function Table({ label, heads, numeric = [], children }: { label: string; heads: string[]; numeric?: number[]; children: ReactNode }) {
  return (
    <div className="overflow-x-auto" tabIndex={0} role="region" aria-label={label}>
      <table className="w-full text-sm" aria-label={label}>
        <thead>
          <tr>
            {heads.map((h, i) => (
              <th key={h} scope="col" className={cn("px-2 py-1 text-left font-medium text-muted-foreground", numeric.includes(i) && "text-right")}>
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  );
}

export const td = "px-2 py-1 align-top";
export const tdNum = "px-2 py-1 align-top text-right tabular-nums";

/** drill.html "events": the raw events of a task or a session. */
export function Events({ events, views, tz }: { events: ObsEvent[] | null; views: EventView[]; tz: number }) {
  if (!events?.length) return <Muted>{TaskText.NoEvents}</Muted>;
  const C = TaskText.ECol;
  return (
    <Table label={TaskText.EventsTable} heads={[C.Time, C.Event, C.Role, C.Session, C.Detail]}>
      {zip(events, views, TaskText.EventsTable).map(({ a: e, b: v }, i) => (
        <tr key={i}>
          <td className={td}>{when(e.ts, tz)}</td>
          <td className={td}>{e.event}</td>
          <td className={td}>{e.role}</td>
          <td className={td}>
            {e.session_id && (
              <a href={v.href}>
                <code>{short(e.session_id)}</code>
              </a>
            )}
          </td>
          <td className={cn(td, "break-all")}>
            <code>{v.summary}</code>
          </td>
        </tr>
      ))}
    </Table>
  );
}

/** drill.html "originevidence": the way back to, or the note about, the task's origin factory. */
export function OriginNote({ o, allHref }: { o: OriginEvidence | null; allHref: string }) {
  if (!o) return null;
  if (o.BackHref)
    return (
      <p>
        <a href={o.BackHref} rel="noreferrer">
          {o.BackLabel}
        </a>
      </p>
    );
  return (
    <>
      {o.Href && (
        <p className="flex gap-2">
          <a href={o.Href} rel="noreferrer">
            {TaskText.OpenOrigin}
          </a>
          <span>{o.Factory}</span>
        </p>
      )}
      <p className="text-muted-foreground">
        {o.Note}
        {!o.Href && allHref && (
          <>
            {" "}
            <a href={allHref}>{TaskText.CheckAll}</a>.
          </>
        )}
      </p>
    </>
  );
}

/** drill.html "taskdecisions": the open decisions with upstream's approve, hold and answer forms when signed in. */
export function Decisions({ d, tz }: { d: TaskActions | null; tz: number }) {
  if (!d) return null;
  const open = d.Open ?? [];
  return (
    <section id="decisions" aria-labelledby="decisions-h" className={cn(PANEL, "p-3 space-y-3")}>
      <div className="flex items-baseline justify-between">
        <h2 id="decisions-h" className="font-semibold">
          {TaskText.Decide}
        </h2>
        <a href={d.Inbox}>{TaskText.ReturnInbox}</a>
      </div>
      {d.Flash && (
        <p role={d.FlashBad ? "alert" : "status"} className={cn(d.FlashBad && "text-destructive")}>
          {d.Flash}
        </p>
      )}
      {d.Unavailable ? (
        <Muted>{d.Unavailable}</Muted>
      ) : (
        <>
          {open.length ? (
            <>
              {!d.Signed && <p className="text-muted-foreground"><SignInNote text={TaskText.SignIn} /></p>}
              {open.map((r) => (
                <article key={r.ask} aria-labelledby={`decision-${r.ask}`} className={cn(PANEL, "space-y-2 p-3")}>
                  <h3 id={`decision-${r.ask}`} className="flex gap-2 font-medium">
                    {TaskText.Question(r.ask)} <StateBadge tone={Tone.Warn}>{r.Status}</StateBadge>
                    {r.T3 && <StateBadge tone={Tone.Bad}>{TaskText.T3}</StateBadge>}
                  </h3>
                  <p className="whitespace-pre-wrap">{r.Text}</p>
                  {r.Held && <Muted>{r.Approve ? TaskText.ApplyHead(short(r.Head), r.Round) : r.NoApprove}</Muted>}
                  {d.Signed && (
                    <div className="flex flex-wrap items-end gap-2">
                      {r.Held && <HoldActs run={r.Run} back={d.Back} bind={r} canApprove={r.Approve} approveLabel={r.T3 ? TaskText.ApproveT3 : TaskText.Approve} keepLabel={TaskText.KeepHolding} />}
                      {r.Open &&
                        (r.Held ? (
                          <details>
                            <summary className="cursor-pointer text-sm">{TaskText.AnswerChange}</summary>
                            <TextAnswer ask={r.ask} back={d.Back} bind={r} idPrefix="decision-answer" label={TaskText.YourAnswer(r.ask)} send={TaskText.SendAnswer(!!r.Release)} />
                          </details>
                        ) : (
                          <TextAnswer ask={r.ask} back={d.Back} idPrefix="decision-answer" label={TaskText.YourAnswer(r.ask)} send={TaskText.SendAnswer(!!r.Release)} />
                        ))}
                    </div>
                  )}
                </article>
              ))}
            </>
          ) : (
            <Muted>{TaskText.NoOpenDecision}</Muted>
          )}
          {d.Recent?.length ? (
            <>
              <h3 className="font-medium">{TaskText.Recent}</h3>
              {d.Recent.map((r) => (
                <Fold
                  key={r.ask}
                  summary={
                    <>
                      {TaskText.RecordLine(r.ask, r.Status)} {r.Answered && <time dateTime={r.Answered}>{when(r.Answered, tz)}</time>}
                    </>
                  }
                >
                  {() => (
                    <div className="space-y-1">
                      <p>{r.Outcome}</p>
                      <p className="whitespace-pre-wrap">{r.Text}</p>
                      {r.Answer && (
                        <>
                          <p>
                            <b>{TaskText.RecordedAnswer}</b>
                          </p>
                          <p className="whitespace-pre-wrap">{r.Answer}</p>
                        </>
                      )}
                    </div>
                  )}
                </Fold>
              ))}
              <Muted>
                {TaskText.RecentNote} <a href={d.Back}>{TaskText.ReloadDecisions}</a>
                {TaskText.RecentTail}
              </Muted>
            </>
          ) : null}
        </>
      )}
    </section>
  );
}
