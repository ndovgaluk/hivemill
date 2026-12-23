// HM-20: the Waiting box's dialog: every wait of the Waiting lane, what was open during it, and the steps around it.
import { useState } from "react";

import { NEW_TAB, NEW_TAB_REL } from "../diagram/BoxNode";
import { NodeId, SelectionKind } from "../constants";
import { fmtDuration } from "../format";
import { timeOrder, useSelection } from "../selection";
import { markName, tickLabel } from "../timeline/time";
import type { FlowData, FlowEvent, Span } from "../types";
import { Dialog } from "./Dialog";
import styles from "./instructions.module.css";

export const WaitsText = {
  Title: (box: string) => `${box}: waits`,
  List: "Waits",
  Count: (n: number) => `${n} in time order`,
  None: "No waits: a session was running the whole time.",
  Before: "Before this wait",
  During: "During this wait",
  After: "After this wait",
  NothingDuring: "No messages or events during this wait.",
  Link: (label: string) => `${label} ↗`,
} as const;
const T = WaitsText;

type Wait = Span & { start_s: number; end_s: number };

export const waitsOf = (data: FlowData): Wait[] =>
  data.lanes
    .filter((l) => l.node === NodeId.Wait)
    .flatMap((l) => l.rows.flatMap((r) => r.spans))
    .filter((s): s is Wait => s.start_s !== null && s.end_s !== null)
    .sort((a, b) => a.start_s - b.start_s);

export const waitRange = (data: FlowData, w: Wait) =>
  `${tickLabel(data.start, w.start_s, false)} – ${tickLabel(data.start, w.end_s, false)} · ${fmtDuration(w.end_s - w.start_s)}`;

export function WaitsDialog({ data, label, onClose }: { data: FlowData; label: string; onClose: () => void }) {
  const sel = useSelection();
  const waits = waitsOf(data);
  const [at, setAt] = useState(0);
  const w = waits[at];
  const timed = timeOrder(data.events.filter((e) => e.t_s !== null));
  const jump = (e: FlowEvent) => {
    sel.select({ kind: SelectionKind.Event, id: e.id });
    onClose();
  };
  const step = (e: FlowEvent) => (
    <li key={e.id}><button type="button" className={styles.waitStep} onClick={() => jump(e)}>{markName(e)}</button></li>
  );
  const before = w && timed.filter((e) => e.t_s! <= w.start_s).at(-1);
  const during = w ? timed.filter((e) => e.t_s! > w.start_s && e.t_s! < w.end_s) : [];
  const after = w && timed.find((e) => e.t_s! >= w.end_s);
  return (
    <Dialog title={T.Title(label)} onClose={onClose} wide aside={T.Count(waits.length)}>
      <div className={styles.viewer}>
        <div className={styles.side}>
          <ol className={styles.list} aria-label={T.List}>
            {waits.map((x, i) => (
              <li key={x.start_s}>
                <button type="button" aria-pressed={i === at} onClick={() => setAt(i)}>
                  <span className={styles.meta}>{waitRange(data, x)}</span>
                  <span className={styles.what}>{x.note}</span>
                </button>
              </li>
            ))}
          </ol>
        </div>
        {w ? (
          <article className={styles.pane}>
            <h3 className={styles.subject}>{w.note}</h3>
            <p className={styles.meta}>{waitRange(data, w)}</p>
            {w.links?.length ? (
              <p>{w.links.map((l) => (
                <a key={l.url} className={styles.waitStep} href={l.url} target={NEW_TAB} rel={NEW_TAB_REL}>{T.Link(l.label)}</a>
              ))}</p>
            ) : null}
            {before ? <section aria-label={T.Before}><h4>{T.Before}</h4><ul className={styles.waitSteps}>{step(before)}</ul></section> : null}
            <section aria-label={T.During}>
              <h4>{T.During}</h4>
              {during.length ? <ul className={styles.waitSteps}>{during.map(step)}</ul> : <p className={styles.muted}>{T.NothingDuring}</p>}
            </section>
            {after ? <section aria-label={T.After}><h4>{T.After}</h4><ul className={styles.waitSteps}>{step(after)}</ul></section> : null}
          </article>
        ) : <p className={styles.muted}>{T.None}</p>}
      </div>
    </Dialog>
  );
}
