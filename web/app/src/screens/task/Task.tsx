import { PANEL } from "@/components/panel";
import { PriceLine, priceOf } from "@/components/PriceLine";
import { FlowSection } from "../flow/FlowPage.tsx";
import { Scope } from "../../flow/constants.ts";
import type { ReactNode } from "react";
import { GateMarks, gateOf, type GateDerived } from "../../components/GateMarks.tsx";
import { TsrChips, tsrOf, type TsrDerived } from "../../components/TsrChip.tsx";

import { cn } from "@/lib/utils";
import type { Crumb } from "../../api.ts";
import { Tone } from "../../components/text.ts";
import { IdChip, StateBadge } from "../../components/pieces.tsx";
import { dur, short, took, usd, when } from "../../lib/format.ts";
import type { ScreenProps } from "../registry.ts";
import { derivedOf, zip } from "../work/common.tsx";
import { Muted, Toned } from "../work/TaskTable.tsx";
import { Card, Decisions, Events, Facts, Fold, OriginNote, Pre, Table, td, tdNum } from "./parts.tsx";
import { TaskText } from "./text.ts";
import { PROMPT_SENT, TaskDerivedKey, type InvStep, type RunAttempt, type TaskDerived, type TaskPage } from "./types.ts";
import { Ctl } from "@/lib/controls";

const toneText: Record<string, string> = { [Tone.Bad]: "text-destructive", [Tone.Warn]: "text-amber-700 dark:text-amber-400", [Tone.Ok]: "text-green-700 dark:text-green-400" };

function CrumbLink({ c }: { c: Crumb | undefined }) {
  return c ? <a href={c.Href}>{c.Label}</a> : null;
}

/** The task's head on both views: key and title, the state sentence, the view tabs. */
function Head({ p, x, history, tsr, gate, children }: { p: TaskPage; x: TaskDerived; history: boolean; tsr: TsrDerived; gate?: GateDerived; children?: ReactNode }) {
  const run = p.Run;
  return (
    <section aria-label={TaskText.TaskLabel} className="space-y-1">
      <div className="flex flex-wrap items-baseline gap-x-3">
        <h2 className="font-semibold">
          <IdChip id={p.Task.task} /> ·{" "}
          {p.TaskTitle || <span className="text-muted-foreground">{p.Foreign && history ? TaskText.NoTitleHere : TaskText.NoTitleRecorded}</span>}
          <TsrChips tsr={tsr} task={p.Task.task} />
        </h2>
        {run && (
          <p>
            <StateBadge tone={run.StateClass}>{run.State}</StateBadge> {run.More && <span className="text-muted-foreground">{run.More}</span>}
          </p>
        )}
      </div>
      <GateMarks gate={gate} />
      <nav aria-label={TaskText.Views} className="flex gap-1 text-sm">
        {[
          [TaskText.ViewInvestigate, x.investigate_href, !history],
          [TaskText.ViewHistory, x.history_href, history],
        ].map(([label, href, on]) => (
          <a key={label as string} href={href as string} aria-current={on ? "page" : undefined} className={cn(Ctl.Pill, on && Ctl.PillOn)}>
            {label}
          </a>
        ))}
      </nav>
      {children}
      {p.TermsNote && !p.Foreign && <Muted>{p.TermsNote}</Muted>}
    </section>
  );
}

function Prompt({ chars, cut, text }: { chars: number; cut: boolean; text: string }) {
  return <Fold summary={TaskText.ShowPrompt(chars, cut)}>{() => <Pre>{text}</Pre>}</Fold>;
}

function Attempt({ a, inspect, sessions, foreign }: { a: RunAttempt; inspect: string; sessions: string[]; foreign: boolean }) {
  const rows = a.Rows ?? [];
  return (
    <Fold
      id={`attempt-${a.N}`}
      open={a.Open}
      className={cn(PANEL, "p-2")}
      summary={
        <span className="inline-flex flex-wrap gap-3">
          <b>{TaskText.Attempt(a.N)}</b>
          <span>{a.When}</span>
          {a.Sec > 0 && <span>{dur(a.Sec)}</span>}
          <span>{TaskText.StepCount(a.Steps)}</span>
          <span className={cn(a.Bad && "text-destructive")}>{a.End}</span>
        </span>
      }
    >
      {() => (
        <>
          <Table label={TaskText.StepsOf(a.N)} heads={[TaskText.TimeCol, TaskText.PhaseCol, TaskText.WhatCol]}>
            {rows.map((r, i) => (
              <tr key={i} id={r.ID || undefined} className={cn(r.NewPhase && "border-t")}>
                <td className={td}>
                  <code>{r.Clock}</code>
                </td>
                <td className={td}>{r.NewPhase ? r.Phase : <span className="sr-only">{r.Phase}</span>}</td>
                <td className={cn(td, r.Bad && "text-destructive")}>
                  {r.Long ? (
                    <details>
                      <summary className="line-clamp-2 cursor-pointer">{r.Text}</summary>
                    </details>
                  ) : (
                    r.Text
                  )}
                  {r.Times > 1 && <Muted> {TaskText.Times(r.Times)}</Muted>}
                  {sessions[i] && (
                    <>
                      {" "}
                      <a href={sessions[i]}>{foreign ? TaskText.ViewSessionEvents : TaskText.ReadTranscript}</a>
                    </>
                  )}
                  {r.Prompt && <Prompt chars={r.Prompt.chars} cut={r.Prompt.truncated} text={r.Prompt.text} />}
                </td>
              </tr>
            ))}
          </Table>
          <p>
            <a href={inspect}>{TaskText.InspectAttempt(a.N)}</a>
          </p>
        </>
      )}
    </Fold>
  );
}

/** drill.html "task": the long view (view=history). */
function History({ env, p, x }: { env: ScreenProps["env"]; p: TaskPage; x: TaskDerived }) {
  const run = p.Run;
  const tz = env.tz_offset_min;
  const attempts = run?.Attempts ?? [];
  const crumbs = env.crumbs ?? [];
  const sessions = p.Sessions ?? [];
  const S = TaskText.SCol;
  return (
    <div className="space-y-3">
      <Head p={p} x={x} history tsr={tsrOf(env)} gate={gateOf(env)}>
        <p className="flex flex-wrap items-center gap-3 text-sm">
          <a href={x.investigate_href}>
            {TaskText.InvestigateRun}
          </a>
          {x.pr_href && (
            <a href={x.pr_href} rel="noreferrer">
              {TaskText.OpenPR(x.pr_num)}
            </a>
          )}
          <span>
            {TaskText.Project} <CrumbLink c={crumbs[1]} />
          </span>
          <GoalTeam env={env} p={p} />
          <span>{TaskText.Machine(p.Task.machine ?? "")}</span>
          {p.Task.harness && <span>{TaskText.Harness(p.Task.harness)}</span>}
        </p>
        {p.Foreign && <Muted>{TaskText.ForeignHistory(x.origin)}</Muted>}
        <OriginNote o={p.OriginView} allHref={x.all_href} />
        {run?.Facts?.length ? <Facts rows={run.Facts.map((f) => [f.Label, f.Text])} /> : null}
        <nav aria-label={TaskText.OnThisPage} className="flex flex-wrap gap-3 text-sm">
          <span className="text-muted-foreground">{TaskText.OnThisPage}</span>
          {(run?.Jumps ?? []).map((j) => (
            <a key={j.Href} href={j.Href}>
              {j.Label}
            </a>
          ))}
          {attempts.length > 0 && (
            <>
              <a href="#phases">{TaskText.TocPhases}</a>
              <a href="#steps">{TaskText.TocSteps}</a>
            </>
          )}
          {p.Decisions && <a href="#decisions">{TaskText.TocDecide}</a>}
          {run?.Questions?.length ? <a href="#questions">{TaskText.TocQuestions}</a> : null}
          <a href="#sessions">{p.Foreign ? TaskText.TocSessionsForeign : TaskText.TocSessions}</a>
          <a href="#reference">{TaskText.TocAll}</a>
        </nav>
      </Head>
      <PriceLine price={priceOf(env)} />
      <FlowSection scope={Scope.Task} id={p.Task.key} />
      <Decisions d={p.Decisions} tz={tz} />
      {run && attempts.length > 0 && (
        <>
          <Card id="phases" title={TaskText.Phases}>
            <p>{run.Lede}</p>
            <p>
              <a href={x.investigate_href}>{TaskText.OpenTimeline}</a>
            </p>
            <Table label={TaskText.PhasesTable} heads={[TaskText.PhaseCol, TaskText.TimeCol, TaskText.ShareCol, TaskText.CostCol, TaskText.WhatCol]} numeric={[1, 3]}>
              {zip(run.Phases ?? [], x.phase_cost, TaskText.PhasesTable).map(({ a: ph, b: cost }) => (
                <tr key={ph.Name} className={cn(ph.Now && "bg-muted")} aria-current={ph.Now ? "step" : undefined}>
                  <th scope="row" className={cn(td, "text-left font-medium")}>
                    {ph.Name}
                  </th>
                  {ph.Reached ? (
                    <>
                      <td className={tdNum}>{ph.Sec > 0 && dur(ph.Sec)}</td>
                      <td className={td}>{ph.Sec > 0 && run.MaxSec > 0 && <progress max={run.MaxSec} value={ph.Sec} aria-hidden="true" />}</td>
                      <td className={tdNum}>{cost}</td>
                      <td className={td}>{ph.Text}</td>
                    </>
                  ) : (
                    <td colSpan={4} className={cn(td, "text-muted-foreground")}>
                      {TaskText.NotReached}
                    </td>
                  )}
                </tr>
              ))}
            </Table>
            <Fold summary={TaskText.PhasesMeaning}>{() => <Muted>{TaskText.PhasesHelp}</Muted>}</Fold>
          </Card>
          <Card id="steps" title={TaskText.Steps}>
            <p>{TaskText.StepsLede}</p>
            <Muted>{attempts.length > 1 ? TaskText.StepsMany : TaskText.StepsOne}</Muted>
            {zip(attempts, x.inspect, TaskText.Steps).map(({ a, b: inspect }, i) => (
              <Attempt key={a.N} a={a} inspect={inspect} sessions={x.row_sessions[i] ?? []} foreign={p.Foreign} />
            ))}
          </Card>
        </>
      )}
      {run?.Questions?.length ? (
        <Card id="questions" title={TaskText.Questions}>
          <p>{TaskText.QuestionsLede}</p>
          <Table label={TaskText.QuestionsTable} heads={[TaskText.TimeCol, TaskText.WhatCol]}>
            {run.Questions.map((q, i) => (
              <tr key={i}>
                <td className={td}>{when(q.TS, tz)}</td>
                <td className={td}>{q.Summary}</td>
              </tr>
            ))}
          </Table>
        </Card>
      ) : null}
      <Card id="sessions" title={p.Foreign ? TaskText.TocSessionsForeign : TaskText.TocSessions}>
        {sessions.length ? (
          <>
            <Table label={TaskText.SessionsTable} heads={[S.Session, S.Role, S.Model, S.Machine, S.Started, S.Took, S.Cost, S.Tokens]} numeric={[5, 6, 7]}>
              {zip(sessions, x.sessions, TaskText.SessionsTable).map(({ a: s, b: v }) => (
                <tr key={s.id}>
                  <td className={td}>
                    <a href={v.href}>
                      <code>{short(s.id)}</code>
                    </a>{" "}
                    <span className="text-xs">
                      {p.Foreign ? (
                        <a href={v.href}>{TaskText.ViewSessionEvents}</a>
                      ) : (
                        <>
                          <a href={`${v.href}#transcript`}>{TaskText.ReadTranscriptShort}</a> · <a href={`${v.tools_href}#transcript`}>{TaskText.ToolCalls}</a>
                        </>
                      )}
                    </span>
                  </td>
                  <td className={td}>{s.role}</td>
                  <td className={td}>
                    {s.model}
                    {s.effort && <Muted> {s.effort}</Muted>}
                  </td>
                  <td className={td}>{s.machine}</td>
                  <td className={td}>{when(s.start, tz)}</td>
                  <td className={tdNum}>{s.end ? took(s.start, s.end) : TaskText.Running}</td>
                  <td className={tdNum}>
                    <Toned cell={v.cost} />
                  </td>
                  <td className={tdNum}>{v.tokens}</td>
                </tr>
              ))}
            </Table>
            <Muted>{TaskText.TokensNote}</Muted>
          </>
        ) : (
          <Muted>{TaskText.NoSession}</Muted>
        )}
      </Card>
      <Card id="reference" title={TaskText.Reference}>
        <Facts
          rows={[
            [TaskText.TraceId, <code key="t">{x.trace_id}</code>],
            [TaskText.Data, <a key="d" href={x.json_href}>{TaskText.AsJSON}</a>],
          ]}
        />
        <Fold id="events" summary={TaskText.AllEvents(p.Events?.length ?? 0)}>
          {() => <Events events={p.Events} views={x.events} tz={tz} />}
        </Fold>
      </Card>
    </div>
  );
}

function Inspector({ s, missing, p, x, tz }: { s: InvStep | null; missing: boolean; p: TaskPage; x: TaskDerived; tz: number }) {
  return (
    <section id="inspector" tabIndex={-1} aria-label={TaskText.Inspector} className={cn(PANEL, "p-3 space-y-2")}>
      <h3 className="font-semibold">{TaskText.InspectorH}</h3>
      {missing ? (
        <>
          <h2 className="font-semibold">{TaskText.MissingH}</h2>
          <p>{TaskText.MissingBody}</p>
          <a href={x.investigate_href}>{TaskText.SelectCurrent}</a>
        </>
      ) : s ? (
        <>
          <h2 className={cn("font-semibold", toneText[s.Tone])}>{s.Text}</h2>
          <Muted>{TaskText.StepMeta(when(s.ts, tz), s.Phase, s.Attempt)}</Muted>
          <Facts
            rows={[
              [TaskText.Event, <code key="k">{s.kind}</code>],
              ...(s.role ? ([[TaskText.Role, s.role]] as [string, ReactNode][]) : []),
              ...(s.model ? ([[TaskText.Model, s.model]] as [string, ReactNode][]) : []),
              [TaskText.StepCost, TaskText.NotAttributed],
            ]}
          />
          <h3 className="font-medium">{TaskText.Evidence}</h3>
          <Pre>{s.summary}</Pre>
          {s.Prompt ? (
            <>
              <h3 className="font-medium">{TaskText.RecordedPrompt}</h3>
              <Muted>{TaskText.PromptChars(s.Prompt.chars, s.Prompt.truncated)}</Muted>
              <Pre>{s.Prompt.text}</Pre>
            </>
          ) : (
            s.kind === PROMPT_SENT && <Muted>{TaskText.NoPromptText}</Muted>
          )}
          {s.SessionHref && (
            <p>
              <a href={s.SessionHref}>{p.Foreign ? TaskText.ViewSessionEvents : TaskText.ReadTranscript}</a>
            </p>
          )}
          {x.selected_pr && (
            <p>
              <a href={x.selected_pr} rel="noreferrer">
                {TaskText.OpenRecordedPR}
              </a>
            </p>
          )}
          <Fold summary={TaskText.Provenance}>
            {() => (
              <>
                <Facts
                  rows={[
                    [TaskText.TaskLabel, p.Task.task],
                    [TaskText.RecordedAt, s.ts],
                    [TaskText.EvidenceKey, <code key="id">{s.ID}</code>],
                  ]}
                />
                <Muted>{TaskText.ProvenanceNote}</Muted>
              </>
            )}
          </Fold>
        </>
      ) : (
        <Muted>{TaskText.SelectStep}</Muted>
      )}
    </section>
  );
}

/** investigate.html: lanes of the run's time, the recorded steps, model usage and the selected step. */
const GOAL_PATH = "/goal"; // the goal page's route, as the server's crumbs link it

/** HM-88: the run's team on the Go runner is the roles of its sessions, in the order they first worked. */
export function teamOf(sessions: { role?: string }[] | null | undefined): string {
  return [...new Set((sessions ?? []).map((s) => s.role).filter(Boolean))].join(", ");
}

/** HM-88: the goal link and the team, for the header line of both views ("" parts left out). */
function GoalTeam({ env, p }: { env: ScreenProps["env"]; p: TaskPage }) {
  const goal = (env.crumbs ?? []).find((c) => new URL(c.Href, location.origin).pathname === GOAL_PATH);
  const team = teamOf(p.Sessions);
  return (
    <>
      {goal && (
        <span>
          {TaskText.Goal} <CrumbLink c={goal} />
          {p.GoalTitle && ` ${p.GoalTitle}`}
        </span>
      )}
      {team && <span>{TaskText.Team(team)}</span>}
    </>
  );
}

function Investigate({ env, p, x }: { env: ScreenProps["env"]; p: TaskPage; x: TaskDerived }) {
  const v = p.Investigation!;
  const tz = env.tz_offset_min;
  const act = !!p.Decisions && (!!p.Decisions.Open?.length || !!p.Decisions.Flash);
  return (
    <section aria-label={TaskText.Investigation} className="space-y-3">
      <Head p={p} x={x} history={false} tsr={tsrOf(env)} gate={gateOf(env)}>
        <p className="flex flex-wrap gap-3 text-sm">
          <a href={x.history_href}>{TaskText.FullHistory}</a>
          <GoalTeam env={env} p={p} />
          {x.pr_href && (
            <a href={x.pr_href} rel="noreferrer">
              {TaskText.OpenPR(x.pr_num)}
            </a>
          )}
          <a href={x.machines_href}>{TaskText.MachineResources}</a>
        </p>
        {p.Foreign && <Muted>{TaskText.RemoteTask}</Muted>}
        <OriginNote o={p.OriginView} allHref={x.all_href} />
      </Head>
      <PriceLine price={priceOf(env)} />
      <FlowSection scope={Scope.Task} id={p.Task.key} />
      {act && <Decisions d={p.Decisions} tz={tz} />}
      <div className="grid gap-3 lg:grid-cols-[1fr_minmax(0,24rem)]">
        <div className="space-y-3">
          <section id="phases" aria-labelledby="inv-phases-h" className={cn(PANEL, "p-3 space-y-2")}>
            <h3 id="inv-phases-h" className="font-semibold">
              {TaskText.SpentTime}
            </h3>
            {v.Lanes?.length ? (
              <>
                <div className="flex justify-between text-xs text-muted-foreground">
                  <time>{when(v.Start, tz)}</time>
                  <time>{when(v.End, tz)}</time>
                </div>
                {v.Lanes.map((l) => (
                  <div key={l.Name} className="grid grid-cols-[8rem_1fr] items-center gap-2">
                    <span className="text-sm">
                      {l.Name} <small className="text-muted-foreground">{dur(l.Sec)}</small>
                    </span>
                    <svg viewBox="0 0 1000 36" preserveAspectRatio="none" className="h-9 w-full rounded bg-muted fill-primary" role="group" aria-label={TaskText.LaneLabel(l.Name)}>
                      {(l.Spans ?? []).map((s) => (
                        <a key={s.Href} href={`${s.Href}#inspector`} aria-label={s.Label}>
                          <title>{s.Label}</title>
                          <rect x={s.X} y={4} width={s.Width} height={28} rx={4} />
                        </a>
                      ))}
                    </svg>
                  </div>
                ))}
              </>
            ) : null}
            <Muted>{v.TimingNote}</Muted>
            <p className="text-sm text-muted-foreground">{TaskText.MachinesNote}</p>
          </section>
          <div className="grid gap-3 md:grid-cols-2">
            <section id="steps" aria-labelledby="inv-steps-h" className={cn(PANEL, "p-3 space-y-2")}>
              <h3 id="inv-steps-h" className="font-semibold">
                {TaskText.RecordedSteps}
              </h3>
              {v.Total > 0 ? (
                <>
                  <Muted>{TaskText.StepsRange(v.First, v.Last, v.Total)}</Muted>
                  <ol className="space-y-1">
                    {(v.Steps ?? []).map((s) => (
                      <li key={s.ID}>
                        <a href={`${s.Href}#inspector`} aria-current={s.Active ? "true" : undefined} className={cn("block rounded p-1", s.Active && "bg-muted")}>
                          <span className={cn("line-clamp-2", toneText[s.Tone])}>{s.Text}</span>
                          <span className="block text-xs text-muted-foreground">{TaskText.StepMeta(when(s.ts, tz), s.Phase, s.Attempt)}</span>
                        </a>
                      </li>
                    ))}
                  </ol>
                  <nav aria-label={TaskText.StepPages} className="flex gap-3">
                    {v.Previous && <a href={v.Previous}>{TaskText.Earlier}</a>}
                    {v.Next && <a href={v.Next}>{TaskText.Later}</a>}
                  </nav>
                </>
              ) : (
                <Muted>{TaskText.NoSteps}</Muted>
              )}
            </section>
            <section id="sessions" aria-labelledby="inv-usage-h" className={cn(PANEL, "p-3 space-y-2")}>
              <h3 id="inv-usage-h" className="font-semibold">
                {TaskText.ModelUsage}
              </h3>
              <p className="text-lg font-semibold">
                {v.Known > 0 ? (
                  <>
                    {usd(v.USD)} <Muted>{TaskText.Estimated}</Muted>
                  </>
                ) : (
                  TaskText.Unknown
                )}
              </p>
              <Muted>{TaskText.Priced(v.Known, v.Sessions)}</Muted>
              <p className="text-sm text-muted-foreground">{TaskText.UsageNote}</p>
              {zip(p.Sessions ?? [], x.sessions, TaskText.ModelUsage).map(({ a: s, b: u }) => (
                <div key={s.id} className="flex flex-wrap justify-between gap-2 text-sm">
                  <a href={u.href}>
                    {s.role || TaskText.SessionWord} · {short(s.id)}
                  </a>
                  <span>{u.usage}</span>
                </div>
              ))}
            </section>
          </div>
        </div>
        <Inspector s={v.Selected} missing={v.Missing} p={p} x={x} tz={tz} />
      </div>
      {!act && <Decisions d={p.Decisions} tz={tz} />}
    </section>
  );
}

/** /task?k= : Investigate (the default) or the long history (view=history), as upstream's drill.html picks them. */
export function Task({ env }: ScreenProps) {
  const p = env.page as unknown as TaskPage;
  const x = derivedOf<TaskDerived>(env, TaskDerivedKey.Task);
  if (!p.Task || !x) return null;
  return p.Investigation ? <Investigate env={env} p={p} x={x} /> : <History env={env} p={p} x={x} />;
}
