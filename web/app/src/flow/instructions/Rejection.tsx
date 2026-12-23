// HM-21: the facts of a rejection, shown in every dialog preview whether or not the text is allowed.
import { IdChip } from "../../components/pieces.tsx";
import { NEW_TAB, NEW_TAB_REL } from "../diagram/BoxNode";
import { SelectionKind } from "../constants";
import { fmtDuration } from "../format";
import { useSelection } from "../selection";
import type { FlowData, FlowEvent, Rejection } from "../types";
import styles from "./instructions.module.css";

export const RejectionText = {
  Heading: "Why it was rejected",
  Cause: "Cause",
  NoCause: "cause not recorded",
  Source: "By",
  Task: "Task",
  PR: "Pull request",
  PRLink: "PR ↗",
  Round: "Round",
  RoundOf: (r: Rejection) => `${r.round} of ${r.rounds}`,
  Rework: "Rework",
  ReworkAfter: (s: number) => `started after ${fmtDuration(s)}`,
  NotStarted: "not started",
  Outcome: "Outcome",
  NotPassed: "not passed since",
  Details: "Details",
  Next: "What happened next",
  NextAfter: (title: string, s: number) => `${title} (${fmtDuration(s)} later)`,
  Nothing: "nothing yet",
  ShowText: "Show the text",
} as const;
const T = RejectionText;

/** The one-line form a dialog's list row shows: the cause and the task. */
export const rejectionLine = (r: Rejection) => `${r.cause ?? T.NoCause} · ${r.task_id}`;

export function RejectionFacts({ data, r, onClose }: { data: FlowData; r: Rejection; onClose: () => void }) {
  const sel = useSelection();
  const passed = r.resolved_by ? data.events.find((e) => e.id === r.resolved_by) : undefined;
  return (
    <section className={styles.why} aria-label={T.Heading}>
      <h4>{T.Heading}</h4>
      <dl>
        <dt>{T.Cause}</dt>
        <dd>{r.cause ?? T.NoCause}</dd>
        <dt>{T.Source}</dt>
        <dd>{r.source}</dd>
        <dt>{T.Task}</dt>
        <dd><IdChip id={r.task_id} />{r.task_title ? ` · ${r.task_title}` : ""}</dd>
        {r.pr_url && (
          <>
            <dt>{T.PR}</dt>
            <dd>
              <a className={styles.whyLink} href={r.pr_url} target={NEW_TAB} rel={NEW_TAB_REL}>
                {T.PRLink}
              </a>
            </dd>
          </>
        )}
        <dt>{T.Round}</dt>
        <dd>{T.RoundOf(r)}</dd>
        <dt>{T.Rework}</dt>
        <dd>{r.rework_start_s === null ? T.NotStarted : T.ReworkAfter(r.rework_start_s)}</dd>
        <dt>{T.Outcome}</dt>
        <dd>
          {passed ? (
            <button
              type="button"
              className={styles.whyLink}
              onClick={() => {
                sel.select({ kind: SelectionKind.Event, id: passed.id });
                onClose();
              }}
            >
              {passed.title}
            </button>
          ) : (
            T.NotPassed
          )}
        </dd>
      </dl>
    </section>
  );
}

/** HM-29: the facts of a step, for the popover and the inspector: a rejection's, or any other notable step's detail. */
export function EventFacts({ data, ev, onDone }: { data: FlowData; ev: FlowEvent; onDone: () => void }) {
  const sel = useSelection();
  if (ev.rejection) return <RejectionFacts data={data} r={ev.rejection} onClose={onDone} />;
  const d = ev.detail;
  if (!d) return null;
  const next = d.next ? data.events.find((e) => e.id === d.next) : undefined;
  return (
    <section className={styles.why} aria-label={T.Details}>
      <dl>
        {d.cause ? (<><dt>{T.Cause}</dt><dd>{d.cause}</dd></>) : null}
        {d.pr_url ? (
          <>
            <dt>{T.PR}</dt>
            <dd><a className={styles.whyLink} href={d.pr_url} target={NEW_TAB} rel={NEW_TAB_REL}>{T.PRLink}</a></dd>
          </>
        ) : null}
        <dt>{T.Next}</dt>
        <dd>
          {next ? (
            <button type="button" className={styles.whyLink} onClick={() => {
              sel.select({ kind: SelectionKind.Event, id: next.id });
              onDone();
            }}>
              {next.t_s !== null && ev.t_s !== null ? T.NextAfter(next.title, next.t_s - ev.t_s) : next.title}
            </button>
          ) : T.Nothing}
        </dd>
      </dl>
    </section>
  );
}
