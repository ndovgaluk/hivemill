import type { Envelope } from "../api.ts";
import { IdChip } from "./pieces.tsx";

/** derived.tsr (fork_tsr.go): the Taskosaur web address and the linked keys by goal and by task. */
export interface TsrRef {
  key: string;
  kind: string;
}

export interface TsrDerived {
  web_url?: string;
  goals?: Record<string, TsrRef[]>;
  tasks?: Record<string, TsrRef[]>;
}

export const TsrKind = { Story: "story", Child: "child" } as const;

export const TSR_DERIVED = "tsr";
const TSR_TASKS_PATH = "/tasks/";
const WEB_PREFIX = /^https?:\/\//;

export function tsrOf(env: Envelope): TsrDerived {
  return (env.derived[TSR_DERIVED] as TsrDerived | undefined) ?? {};
}

/** The keys linked to a goal or a task (empty when none). */
export function tsrLinks(t: TsrDerived, goalId?: string, taskId?: string): TsrRef[] {
  return [...((goalId && t.goals?.[goalId]) || []), ...((taskId && t.tasks?.[taskId]) || [])];
}

/** A Taskosaur key: a link to address + /tasks/ + key when the address is http or https, else plain text; copies itself. */
export function TsrChip({ k, webUrl }: { k: string; webUrl?: string }) {
  const href = webUrl && WEB_PREFIX.test(webUrl) ? webUrl + TSR_TASKS_PATH + encodeURIComponent(k) : undefined;
  return <IdChip id={k} href={href} external />;
}

/** The chips of one goal or task, in a row; nothing when it has none. */
export function TsrChips({ tsr, goal, task }: { tsr?: TsrDerived; goal?: string; task?: string }) {
  const refs = tsr ? tsrLinks(tsr, goal, task) : [];
  if (!refs.length) return null;
  const web = tsr?.web_url;
  return (
    <span className="ml-1 inline-flex flex-wrap gap-1">
      {refs.map((r) => (
        <TsrChip key={r.key} k={r.key} webUrl={web} />
      ))}
    </span>
  );
}
