// Every enum-like value of the flow JSON contract (DVDG-551 "Shared contract"; Python side: web/flow.py).
// Use the members (NodeId.Coders), never the string literals.

const values = <T extends Record<string, string>>(o: T) => Object.values(o) as T[keyof T][];

export const Scope = { Goal: "goal", Task: "task" } as const;
export type Scope = (typeof Scope)[keyof typeof Scope];
export const SCOPES = values(Scope);

export const NodeId = {
  Boss: "boss",
  Director: "director",
  Lead: "lead",
  System: "system",
  Pm: "pm",
  Coders: "coders",
  Reviewer: "reviewer",   // HM-17: the review gate is two boxes …
  Qa: "qa",
  Gate: "gate",           // … and this is the id of their group (the dashed frame), not a box; in the runner it is a box
  Judge: "judge",
  Main: "main",
  Wait: "wait",
  // HM-50: the workflow engine's boxes (web/flowdefs.py N); Boss, the review gate, Judge, Merged and Wait are shared
  Engine: "engine",
  Architect: "architect",
  Builder: "builder",
  ChildReview: "child_review",
  BranchQa: "branch_qa",
  MergeQueue: "merge_queue",
  Pr: "pr",
  Tests: "tests",
  Land: "land",
  Done: "done",
  // the Go runner's boxes (go/internal/hm/fork_flowdefs.go FlowNode*); Boss, Gate, Judge, Main, Done and Wait are shared
  Planner: "planner",
  Session: "session",
  Ci: "ci",
  Held: "held",
} as const;
export type NodeId = (typeof NodeId)[keyof typeof NodeId];

export const EdgeId = {
  BossDirector: "bd",
  DirectorLead: "dl",
  SystemLead: "sl",
  Bus: "bus",
  PmCoders: "pc",
  CodersGate: "cg",
  GateJudge: "gj",
  JudgeMain: "jm",
  Rework: "rw",
  // HM-50: the engine's arrows (web/flowdefs.py E); their geometry comes with the payload's layout
  BossEngine: "be",
  EngineBuilder: "eb",
  EngineArchitect: "ea",
  ArchitectBuilder: "ab",
  BuildReview: "br",
  Changes: "rb",
  NonConvergence: "ra",
  ReviewQa: "rq",
  QaQueue: "qm",
  QueueFinish: "mf",
  ReviewFinish: "rf",
  PrGate: "pg",
  MainDone: "md",
  GateRework: "fr",
  TestsLand: "tl",
  TestsRed: "tb",
  LandDone: "ld",
  // the Go runner's arrows (fork_flowdefs.go FlowEdge*); JudgeMain (jm, merge) and MainDone (md, close) are shared
  Dispatch: "ps",
  ToGate: "sg",
  Blocked: "gb",
  ToCi: "gc",
  Red: "cr",
  ToJudge: "cj",
  Reject: "jr",
  Hold: "ch",
} as const;
export type EdgeId = (typeof EdgeId)[keyof typeof EdgeId];

export const LaneId = {
  Boss: "boss",
  Director: "director",
  System: "system",
  Lead: "lead",
  Pm: "pm",
  Coders: "coders",
  Reviewer: "reviewer",
  Qa: "qa",
  Judge: "judge",
  Wait: "wait",
  Engine: "engine",
  Builder: "builder",
  ChildReview: "child_review",
  // the Go runner's lanes (fork_flowdefs.go Lanes); Boss, Judge and Wait are shared
  Planner: "planner",
  Session: "session",
  Gate: "gate",
  Ci: "ci",
} as const;
export type LaneId = (typeof LaneId)[keyof typeof LaneId];

export const NodeState = { Done: "done", Live: "live", Fail: "fail", Idle: "idle", Pending: "pending" } as const;
export type NodeState = (typeof NodeState)[keyof typeof NodeState];

export const Severity = { Ok: "ok", Warn: "warn", Bad: "bad" } as const;
export type Severity = (typeof Severity)[keyof typeof Severity];

export const SpanKind = { Work: "work", Wait: "wait", Fail: "fail" } as const;
export type SpanKind = (typeof SpanKind)[keyof typeof SpanKind];

export const EventKind = { Msg: "msg", Status: "status", Verdict: "verdict" } as const;
export type EventKind = (typeof EventKind)[keyof typeof EventKind];

export const SourceTable = { Messages: "messages", Verdicts: "verdicts", Events: "events", Tasks: "tasks",
  Incidents: "incidents" } as const;   // HM-70: incidents live in workflow.db
export type SourceTable = (typeof SourceTable)[keyof typeof SourceTable];

export const FindingTarget = { Node: "node", Edge: "edge", Event: "event" } as const;
export type FindingTarget = (typeof FindingTarget)[keyof typeof FindingTarget];

export const SelectionKind = { Node: "node", Edge: "edge", Event: "event" } as const;
export type SelectionKind = (typeof SelectionKind)[keyof typeof SelectionKind];

/** HM-50: the workflow a goal ran under, and the CI mode that ends an engine run (web/flowdefs.py Kind, Ci). */
export const WorkflowKind = { Old: "old", Simple: "simple", Medium: "medium", Huge: "huge", Runner: "runner" } as const;   // Runner: fork_flowdefs.go
export type WorkflowKind = (typeof WorkflowKind)[keyof typeof WorkflowKind];
export const CiMode = { Github: "github", Local: "local", None: "none" } as const;
export type CiMode = (typeof CiMode)[keyof typeof CiMode];

export const Lens = { Time: "time", Cost: "cost" } as const;
export type Lens = (typeof Lens)[keyof typeof Lens];

/** Edge direction along `from → to`. */
export const Dir = { Forward: 1, Back: -1 } as const;
export type Dir = (typeof Dir)[keyof typeof Dir];

export const Region = { Summary: "summary", Diagram: "diagram", Timeline: "timeline", Inspector: "inspector" } as const;
export type Region = (typeof Region)[keyof typeof Region];

export const TimelineTab = { Lanes: "lanes", Sequence: "sequence" } as const;
export type TimelineTab = (typeof TimelineTab)[keyof typeof TimelineTab];

/** Address parameters mirroring the view (DVDG-564): ?sel=V12 | box:coders | arrow:rw, &tab=lanes, &lens=time. */
export const UrlParam = { Sel: "sel", Tab: "tab", Lens: "lens" } as const;
export const RefPrefix = { Box: "box:", Arrow: "arrow:" } as const;
/** Keyboard shortcut on the focused diagram: copy the reference of the current selection. */
export const COPY_KEY = "c";

export const DialogKind ={ Instructions: "instructions", Findings: "findings", Events: "events", Rejections: "rejections" } as const;
export type DialogKind = (typeof DialogKind)[keyof typeof DialogKind];

export const LoadStatus = { Loading: "loading", Ready: "ready", Error: "error" } as const;
export type LoadStatus = (typeof LoadStatus)[keyof typeof LoadStatus];

/** Grilling DVDG-552 Q5: poll every 30 s, paused while the tab is hidden. */
export const POLL_MS = 30_000;

/** HM-119: the Go console's flow routes (fork_flow.go, fork_flow_metrics.go) and the address parameter of each scope. */
export const FLOW_API = "/api/fork/v1/flow/";
/** HM-120's flow address; since HM-162 it opens the task or goal page (screens/flow/FlowPage.tsx). */
export const FLOW_PAGE = "/fork/flow";
/** HM-162: the pages the flow sits on, as in main's console; UrlParam.Sel selects in it. */
export const FlowHost: Record<Scope, string> = { [Scope.Task]: "/task", [Scope.Goal]: "/goal" };
export const flowPageHref = (scope: Scope, id: string, sel?: string) =>
  `${FlowHost[scope]}?${new URLSearchParams({ [ScopeParam[scope]]: id, ...(sel ? { [UrlParam.Sel]: sel } : {}) })}`;
export const ScopeParam: Record<Scope, string> = { [Scope.Task]: "k", [Scope.Goal]: "g" };

export const flowUrl = (scope: Scope, id: string) => `${FLOW_API}${scope}?${ScopeParam[scope]}=${encodeURIComponent(id)}`;
