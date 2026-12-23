// HM-146: readable words for the story-run engine's states and incident kinds (go/internal/hm/fork_workflow_state.go),
// each with a fallback that still shows an unknown value as it came.

export const RunState = {
  Starting: "starting", Building: "building", Blocked: "blocked", Built: "built", Failed: "failed", Merging: "merging",
  Gating: "gating", Landing: "landing", Linking: "linking", Reporting: "reporting", Closing: "closing",
  Announcing: "announcing", Done: "done", Cancelled: "cancelled",
} as const;

export const ChildState = {
  Todo: "todo", InReview: "in_review", Reviewing: "reviewing", Reviewed: "reviewed", Fixing: "fixing", Stuck: "stuck",
  Blocked: "blocked", Reported: "reported", Done: "done",
} as const;

export const IncidentKind = { Rejection: "rejection", Failure: "failure", Warning: "warning", Escalation: "escalation" } as const;

const RUN_WORDS: Record<string, string> = {
  [RunState.Starting]: "starting", [RunState.Building]: "building", [RunState.Blocked]: "blocked",
  [RunState.Built]: "built, opening the pull request", [RunState.Failed]: "failed", [RunState.Merging]: "in the merge gate",
  [RunState.Gating]: "running the tests", [RunState.Landing]: "landing on main", [RunState.Linking]: "linking commits",
  [RunState.Reporting]: "reporting on the story", [RunState.Closing]: "closing the tasks",
  [RunState.Announcing]: "telling the boss", [RunState.Done]: "done", [RunState.Cancelled]: "cancelled",
};

const CHILD_WORDS: Record<string, string> = {
  [ChildState.Todo]: "to build", [ChildState.InReview]: "waiting for a reviewer", [ChildState.Reviewing]: "in review",
  [ChildState.Reviewed]: "reviewed", [ChildState.Fixing]: "fixing", [ChildState.Stuck]: "stuck at the fix round limit",
  [ChildState.Blocked]: "blocked", [ChildState.Reported]: "merged", [ChildState.Done]: "done",
};

const INCIDENT_WORDS: Record<string, string> = {
  [IncidentKind.Rejection]: "Rejection", [IncidentKind.Failure]: "Failure", [IncidentKind.Warning]: "Warning",
  [IncidentKind.Escalation]: "Escalation",
};

export const UNKNOWN_INCIDENT = "Incident";

const word = (words: Record<string, string>, v: string, other: string) => words[v] ?? `${other} (${v})`;

export const runStateWord = (v: string) => word(RUN_WORDS, v, "state");
export const childStateWord = (v: string) => word(CHILD_WORDS, v, "state");
export const incidentKindWord = (v: string) => word(INCIDENT_WORDS, v, UNKNOWN_INCIDENT);

/** derived.story_run on the goal page (fork_flow_engine.go forkStoryRunView). */
export interface StoryRun {
  story: string;
  workflow: string;
  ci: string;
  ci_text: string;
  state: string;
  children: number;
  reviewed: number;
  open_incidents: number;
}

export const STORY_RUN_DERIVED = "story_run";

export const StoryRunText = {
  Title: "Story run",
  Workflow: (w: string) => `Workflow ${w}`,
  Ci: (ci: string, text: string) => `CI ${ci}: ${text}`,
  State: "Run",
  Reviewed: (n: number, m: number) => `${n} of ${m} children reviewed`,
  Incidents: (n: number) => (n === 1 ? "1 open incident" : `${n} open incidents`),
  ToFlow: "See it in the flow",
} as const;
