import type { Cell, UsageRead } from "../work/types.ts";

/** Upstream's task and session page data as the page JSON carries it (go/internal/hm/obs*.go). */

export interface ObsTask {
  key: string;
  task: string;
  goal?: string;
  project?: string;
  machine?: string;
  harness?: string;
  pr?: string;
}

export interface Prompt {
  chars: number;
  kind: string;
  text: string;
  truncated: boolean;
}

export interface RunRow {
  Bad: boolean;
  Clock: string;
  ID: string;
  Long: boolean;
  NewPhase: boolean;
  Phase: string;
  Prompt: Prompt | null;
  Session: string;
  TS: string;
  Text: string;
  Times: number;
}

export interface RunAttempt {
  N: number;
  Open: boolean;
  Bad: boolean;
  End: string;
  When: string;
  Sec: number;
  Steps: number;
  StepID: string;
  Rows: RunRow[] | null;
}

export interface RunPhase {
  Name: string;
  Now: boolean;
  Reached: boolean;
  Sec: number;
  Text: string;
  USD: number;
}

export interface RunView {
  State: string;
  StateClass: string;
  More: string;
  Lede: string;
  MaxSec: number;
  Facts: { Label: string; Text: string }[] | null;
  Jumps: { Href: string; Label: string }[] | null;
  Phases: RunPhase[] | null;
  Attempts: RunAttempt[] | null;
  Questions: { TS: string; Summary: string }[] | null;
}

export interface InvStep {
  Active: boolean;
  Attempt: number;
  Bad: boolean;
  Href: string;
  ID: string;
  Phase: string;
  Prompt: Prompt | null;
  SessionHref: string;
  Text: string;
  Tone: string;
  kind: string;
  role?: string;
  model?: string;
  summary: string;
  ts: string;
}

export interface InvLane {
  Class: string;
  Name: string;
  Sec: number;
  Spans: { Href: string; Label: string; Width: number; X: number }[] | null;
}

export interface Investigation {
  Start: string;
  End: string;
  Lanes: InvLane[] | null;
  Steps: InvStep[] | null;
  Selected: InvStep | null;
  First: number;
  Last: number;
  Total: number;
  Previous: string;
  Next: string;
  Missing: boolean;
  TimingNote: string;
  Known: number;
  Sessions: number;
  USD: number;
}

export interface DecisionRow {
  ask: number;
  Run: string;
  HoldAsk: number;
  Status: string;
  T3: boolean;
  Text: string;
  Held: boolean;
  Approve: boolean;
  Head: string;
  Round: number;
  NoApprove: string;
  Open: boolean;
  Release: string;
}

export interface DecisionRecord {
  ask: number;
  Status: string;
  Answered: string;
  Outcome: string;
  Text: string;
  Answer: string;
}

export interface TaskActions {
  Back: string;
  Inbox: string;
  Flash: string;
  FlashBad: boolean;
  Signed: boolean;
  Unavailable: string;
  Open: DecisionRow[] | null;
  Recent: DecisionRecord[] | null;
}

export interface ObsSession {
  id: string;
  role?: string;
  model?: string;
  effort?: string;
  machine?: string;
  harness?: string;
  start: string;
  end?: string;
  cost_known: boolean;
  usage: { usd: number; input_tokens: number; output_tokens: number; cache_read_tokens: number; cache_write_tokens: number };
}

export interface ObsEvent {
  ts: string;
  event: string;
  role?: string;
  session_id?: string;
}

export interface Turn {
  Kind: string;
  TS: string;
  Text: string;
  Cut: boolean;
  Tool: string;
  Clip: string;
  Input: string;
  InputCut: boolean;
  Result: string;
  ResultCut: boolean;
  ResultTS: string;
  HasResult: boolean;
  Error: boolean;
}

export interface Transcript {
  Missing: string;
  Omitted: number;
  Turns: Turn[] | null;
}

export interface OriginEvidence {
  BackHref: string;
  BackLabel: string;
  Factory: string;
  Href: string;
  Note: string;
}

/** The task page's page fields. */
export interface TaskPage {
  Task: ObsTask;
  TaskTitle: string;
  GoalTitle: string;
  Foreign: boolean;
  TermsNote: string;
  OriginView: OriginEvidence | null;
  Run: RunView | null;
  Investigation: Investigation | null;
  Decisions: TaskActions | null;
  Sessions: ObsSession[] | null;
  Events: ObsEvent[] | null;
  UsageRead: UsageRead;
}

export interface SessionPage {
  Session: ObsSession;
  Task: ObsTask | null;
  TermsNote: string;
  OriginView: OriginEvidence | null;
  Transcript: Transcript | null;
  Events: ObsEvent[] | null;
}

/** derived.task and derived.session (go/internal/hm/fork_derived_task.go). */
export interface EventView {
  href: string;
  summary: string;
}

export interface SessionRow {
  href: string;
  tools_href: string;
  cost: Cell;
  tokens: string;
  usage: string;
}

export interface TaskDerived {
  investigate_href: string;
  history_href: string;
  machines_href: string;
  json_href: string;
  all_href: string;
  trace_id: string;
  pr_href: string;
  pr_num: string;
  phase_cost: string[];
  inspect: string[];
  row_sessions: string[][];
  sessions: SessionRow[];
  events: EventView[];
  selected_pr: string;
  origin: string;
}

export interface SessionDerived {
  cost: Cell;
  tokens_in: string;
  tokens_out: string;
  tokens_cache_read: string;
  tokens_cache_write: string;
  conversation_href: string;
  tools_href: string;
  tools: boolean;
  tool_count: number;
  back_href: string;
  pr_href: string;
  all_href: string;
  turns: { status: string; elapsed: string }[];
  events: EventView[];
}

export const TaskKind = { Task: "task", Session: "session" } as const;
export const TaskDerivedKey = { Task: "task", Session: "session" } as const;
/** Turn kinds of a transcript (obs_transcript.go). */
export const TurnKind = { User: "user", Assistant: "assistant", Tool: "tool" } as const;
/** The task page's long view (view=history); any other view is Investigate. */
export const TaskView = { Key: "view", History: "history" } as const;
/** investigate.html: a missing prompt text is said only for this event kind. */
export const PROMPT_SENT = "prompt.sent";
