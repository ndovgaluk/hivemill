// HM-120, HM-162: the session page's link into its task's flow (on the task page). Only this file, the payload types
// and constants reach app.js; the debugger itself stays in the lazy flow.js chunk.
import { Scope, flowPageHref } from "./constants";
import { useFlowData } from "./useFlowData";

export const FlowSummaryText = { Flow: "Flow" } as const;

/** A session's link: its task's flow with the session's first event selected once the payload names it. */
export function SessionFlowLink({ taskKey, session }: { taskKey: string; session: string }) {
  const { data } = useFlowData({ scope: Scope.Task, id: taskKey });
  const first = data?.events.filter((e) => e.row === session && e.t_s !== null).sort((a, b) => (a.t_s ?? 0) - (b.t_s ?? 0))[0];
  return (
    <a href={flowPageHref(Scope.Task, taskKey, first?.id)}>
      {FlowSummaryText.Flow}
    </a>
  );
}
