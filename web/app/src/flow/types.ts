// The flow JSON payload (DVDG-551 "Shared contract"). null = unknown, never 0 or a guess.
import type {
  CiMode,
  Dir,
  EdgeId,
  EventKind,
  FindingTarget,
  LaneId,
  NodeId,
  NodeState,
  Scope,
  Severity,
  SourceTable,
  SpanKind,
  WorkflowKind,
} from "./constants";

export interface Tokens {
  input: number;
  output: number;
  cache_read: number;
  cache_write: number;
}

export interface Totals {
  agent_s: number | null;
  tokens: Tokens | null;
  cost: number | null;
  cost_as_of: string | null;
  cost_note: string | null;
  unattributed_cost: number | null;
  /** Goal scope: HQ, lead and other sessions of the goal without a task. */
  overhead_cost?: number | null;
  rejections: number;
  messages: number;
}

export interface Agent {
  name: string;
  status: string;
  work_s: number | null;
  cost: number | null;
  task_id: string | null;
  session_id: string | null;
  after_last_event: unknown;
}

export interface FlowLink { label: string; url: string }

export interface FlowNode {
  id: NodeId;
  label: string;
  state: NodeState;
  work_s: number | null;
  tokens: Tokens | null;
  cost: number | null;
  cost_note: string | null;
  /** The Waiting box only: what nobody is running for. */
  /** The Waiting box only: the wait going on now (work_s is every wait so far). */
  current_s?: number | null;
  note?: string | null;
  /** The Waiting box only: the pull requests it waits on. */
  links?: FlowLink[];
  agents: Agent[];
  /** HM-50: a step the engine does not run yet: drawn dashed, no sessions. Absent from older servers. */
  planned?: boolean;
}

export interface FlowEdge {
  id: EdgeId;
  from: NodeId;
  to: NodeId[];
  label: string;
  wait_s: number | null;
  severity: Severity;
  pending: boolean;
  counts: { forward: number; back: number };
  /** Per task, on the wait edges (pm → coders queue, coders → gate review start). */
  waits: Wait[];
  /** HM-50: an arrow of a step not built yet. */
  planned?: boolean;
}

export interface Wait {
  task_id: string;
  wait_s: number | null;
  start_s: number | null;
  end_s: number | null;
  open: boolean;
  note: string | null;
}

export interface Span {
  start_s: number | null;
  end_s: number | null;
  kind: SpanKind;
  note: string | null;
  /** HM-20: the Waiting lane's PR links. */
  links?: { label: string; url: string }[];
}

export interface LaneRow {
  name: string;
  task_id: string | null;
  spans: Span[];
}

export interface Lane {
  id: LaneId;
  node: NodeId;
  label: string;
  rows: LaneRow[];
}

export interface FlowEvent {
  id: string;
  key: string;
  ref: { table: SourceTable; rowid: number };
  task_id: string | null;
  goal_id: string | null;
  t_s: number | null;
  ts: string;
  lane: LaneId | null;
  row: string | null;
  edge: EdgeId | null;
  dir: Dir | null;
  from: string | null;
  to: string | null;
  from_node: NodeId | null;
  to_node: NodeId | null;
  kind: EventKind;
  severity: Severity;
  title: string;
  is_instruction: boolean;
  /** Rendered and escaped by the server's md(); null when text is off. */
  body_html: string | null;
  tokens: Tokens | null;
  cost: number | null;
  cost_note: string | null;
  cost_exact: boolean;
  /** HM-70: an incident of the workflow engine, with its reason. */
  incident?: Incident;
  /** HM-21: why a rejecting step rejected (fork_flow_reject.go); null on every other event. */
  rejection?: Rejection | null;
  /** HM-29: the facts of any other verdict, warning or failure step; null on the rest. */
  detail?: EventDetail | null;
}

/** HM-29: the full cause (the title is clipped), the PR, and the id of the task's next step. */
export interface EventDetail {
  cause: string | null;
  pr_url: string | null;
  next: string | null;
}

/** HM-21: the facts of one rejection; the Go runner records no head commit with it. */
export interface Rejection {
  source: string;
  cause: string | null;
  task_id: string;
  task_title: string;
  pr_url: string | null;
  round: number;
  rounds: number;
  rework_start_s: number | null;
  resolved_by: string | null;
}

export interface Incident {
  kind: string;
  cause: string;
  summary: string;
  child: string | null;
  round: number | null;
}

/** HM-50: the workflow the scope ran under (kind "old" for the factory's own flow). */
export interface Workflow {
  kind: WorkflowKind;
  origin: string | null;
  ci: CiMode | null;
  ci_text: string | null;
  state: string | null;
  story: string | null;
  /** Why the engine's database could not be read, when it could not. */
  note: string | null;
  /** HM-146: Taskosaur's web address, for the children's key chips (absent when none is set). */
  tsr_web_url?: string;
}

export interface Child {
  key: string;
  story: string;
  state: string;
  rounds: number;
}

export type Pt = [number, number];

/** HM-50: where an engine diagram's boxes, frames and arrows sit, computed by the server. */
export interface Layout {
  canvas: { w: number; h: number };
  boxes: Record<string, { x: number; y: number }>;
  frames: Record<string, { x: number; y: number; w: number; h: number }>;
  edges: Record<string, { points: Pt[]; label: Pt }>;
}

export interface Finding {
  severity: Severity;
  text: string;
  target: { kind: FindingTarget; id: string };
  node: NodeId | null;
}

export interface Phase {
  id: string;
  title: string;
  summary: string;
  event_ids: string[];
  span_refs: unknown[];
}

export interface FlowData {
  scope: Scope;
  id: string;
  goal_id: string | null;
  title: string;
  status: string;
  start: string;
  now: string;
  elapsed_s: number | null;
  show_text: boolean;
  totals: Totals;
  nodes: FlowNode[];
  /** HM-17: boxes that act as one step, drawn in a dashed frame; edges may name the group id as an end.
   *  Optional: a payload from an older server has none. */
  groups?: FlowGroup[];
  edges: FlowEdge[];
  lanes: Lane[];
  events: FlowEvent[];
  findings: Finding[];
  phases: Phase[];
  workflow?: Workflow;
  children?: Child[];
  /** null: the old workflow, drawn with the app's own fixed layout. */
  layout?: Layout | null;
}

export interface FlowGroup {
  id: NodeId;
  label: string;
  nodes: NodeId[];
}
