/** Upstream's overview page data as the page JSON carries it (obs_now_top.go, obs_home.go, obs_pages.go NowPage,
 * obs_board.go, obs_board_page.go, obs_machines_v2.go, obs_limits.go, obs_hub.go) and the fork's derived values
 * (go/internal/hm/fork_derived_overview.go). */
import type { RunPhase, RunRow, RunView } from "../task/types.ts";

export interface Need {
  kind: string;
  task?: string;
  key?: string;
  title?: string;
  text: string;
  age_sec?: number;
  ask?: number;
  project?: string;
  pr?: string;
  href?: string;
}

export interface NowTop {
  Lead: string;
  Needs: number;
  Counts: { working: number; ci: number; merge: number; held: number };
  Planner: string;
  PlannerBad: boolean;
  Spent: number;
  Results: string;
  Look: Need[] | null;
  Project: string;
  More: number;
}

export interface InboxRow extends Need {
  Anchor: string;
  Run: string;
  HoldAsk: number;
  Head: string;
  Round: number;
  Name: string;
  TaskHref: string;
  Held: boolean;
  T3: boolean;
  Release: string;
  Why: string;
  Preview: string;
  Text: string;
  Open: boolean;
  Approve: boolean;
  NoApprove: string;
  Options: { Label: string; Answer: string }[] | null;
  PRN: string;
}

export interface Agents {
  Boss: string;
  BossTone: string;
  BossWhy: string;
  Planner: string;
  PlannerTone: string;
  Project: string;
  Unread: string;
  Rows: { Name: string; Href: string; HistoryHref: string; InvestigateHref: string; Role: string; Machine: string; Elapsed: string; Activity: string }[] | null;
}

export interface UsageMeter {
  Label: string;
  Has: boolean;
  Value: number;
  Low: number;
  High: number;
  Stop: number;
  Aria: string;
  Text: string;
  Word: string;
  Tone: string;
  Sub: string;
}

export interface HomePage {
  Waiting: number;
  Signed: boolean;
  Back: string;
  Flash: string;
  FlashBad: boolean;
  InboxUnset: string;
  Inbox: InboxRow[] | null;
  MoreLine?: string;
  Agents: Agents | null;
  Usage: UsageMeter[] | null;
  Project: string;
  Shipped: {
    Week: number;
    Today: number;
    Spark: string;
    SparkLabel: string;
    FirstTry: string;
    HasMerges: boolean;
    FirstCohort: { first_try: number; merged: number };
    FirstDef: string;
    Days: number;
    Median: string;
  };
}

export interface NowRun {
  key?: string;
  task: string;
  title?: string;
  machine?: string;
  project?: string;
  stage: string;
  age_sec: number;
  sessions: number;
}

export interface NowPlanner {
  machine: string;
  last_event: string;
  last_at: string;
  session: string;
  sessions: number;
}

export interface SourceLine {
  machine: string;
  local?: boolean;
  path?: string;
  Last: string;
  pulled?: string;
  proof_runs?: number;
  proof_minutes?: number;
}

export interface ProjectLine {
  project: string;
  merged: number;
  usd_per_merged_pr: number | null;
  two_plus_rounds_pct: number | null;
  median_hours_to_merge: number | null;
  tasks: number;
  active: number;
  open_asks: number;
  cost_pending?: number;
}

export interface NowPage {
  running: NowRun[] | null;
  planner: NowPlanner[] | null;
  projects: ProjectLine[] | null;
  machines: SourceLine[] | null;
}

export interface HomeDerived {
  tabs: { Key: string; Label: string; N: string; Tone: string; Hint: string; href: string; current: boolean }[];
  look: { href: string; all_projects: boolean }[];
  inbox: { need_word: string; prompts_href: string; investigate_href: string; pr_href: string }[];
  running: { href: string; history_href: string; investigate_href: string; cost: string }[];
  planner_href: string[];
  planner_cost: string[];
  machines: { href: string; last_age: string; last_stale: boolean; pulled_age: string; pulled_stale: boolean }[];
  no_machine_events: boolean;
  portfolio_href: string[];
  portfolio_cost: [string, string, string][];
  board_href: string;
  agents_href: string;
  activity_href: string;
  spend_href: string;
  changelog_href: string;
  limits_href: string;
  spent_today: string;
  spent_week: string;
  all_week: string;
  week_cap: string;
}

export interface BoardCard {
  key?: string;
  task: string;
  title?: string;
  age_sec?: number;
  note?: string;
  at?: string;
  pr?: string;
  href: string;
  on: boolean;
}

export interface BoardGroupView {
  name: string;
  bad: boolean;
  count: number;
  cards: BoardCard[];
  more: BoardCard[];
  more_n: number;
  more_open: boolean;
  listed: number;
}

export interface BoardColumnView {
  id: string;
  name: string;
  count: number;
  text: string;
  groups: BoardGroupView[];
}

export interface BoardDerived {
  line: string;
  all: boolean;
  toggle_href: string;
  columns: BoardColumnView[];
  empty: BoardColumnView[];
  panel: { investigate_href: string; history_href: string; close_href: string; pr_href: string; phase_cost: string; earlier: string } | null;
}

export interface BoardPanel {
  Key: string;
  Task: string;
  Title: string;
  Foreign: boolean;
  Run: RunView | null;
  Phase: RunPhase | null;
  Steps: RunRow[] | null;
  Earlier: number;
}

export interface MachineMeter {
  Kind: string;
  Label: string;
  Max: string;
  Value: string;
  Low: string;
  High: string;
  Optimum: string;
  Aria: string;
  Text: string;
  Word: string;
  Tone: string;
  Sub: string;
}

export interface MachinesDerived {
  Solo: boolean;
  Slots: number;
  InUse: number;
  Free: number;
  ReadyWarn: string;
  ready_text: string;
  AnySeen: boolean;
  Gate: { Open: boolean; Sentence: string; Note: string; Checks: { Name: string; Help: string; Now: string; Limit: string; Tone: string; Word: string }[] | null };
  Cards: {
    ID: string;
    Title: string;
    Name: string;
    Alias: boolean;
    Role: string;
    State: string;
    StateTone: string;
    Seen: string;
    Stale: boolean;
    Down: boolean;
    Tags: string[] | null;
    NoReading: string;
    Meters: MachineMeter[] | null;
    Running: { Task: string; Href: string; InvestigateHref: string }[] | null;
  }[] | null;
  Agents: {
    Live: number;
    Chips: { Label: string; Href: string; N: number; Current: boolean }[] | null;
    Unread: string;
    Heads: { Label: string; Href: string; Num: boolean; Sort: string }[] | null;
    Rows: { Name: string; Href: string; Role: string; Model: string; Machine: string; State: string; Tone: string; Elapsed: string; Activity: string; InvestigateHref: string }[] | null;
    Empty: string;
    EmptyHref: string;
    EmptyLink: string;
  };
}

export interface LimitsPage {
  groups: {
    id: string;
    name: string;
    changed: number;
    limits: { key: string; name: string; help?: string; value: string; default: string; changed: boolean; now?: string; pct?: number; near?: string; cmd: string }[] | null;
  }[] | null;
}

export interface HubNeed extends Need {
  Factory: string;
  DataNote: string;
  Cut?: boolean;
}

export interface HubRow {
  Label: string;
  State: string;
  Note: string;
  Down: number;
  self?: boolean;
  aliases?: { url: string; note?: string }[];
  summary: {
    counts: { working: number; ci: number; merge: number; held: number };
    needs_you_count: number;
    planner: { on: boolean; lost_since?: string; last_wake?: string };
    merged: { today: number };
    machines: unknown[] | null;
  } | null;
}

export interface HubPage {
  Rows: HubRow[] | null;
  Needs: HubNeed[] | null;
  NeedsCount: number;
  Unidentified: number;
}

export interface HubDerived {
  left_out: string;
  needs: { task_href: string; href: string; pr_href: string; tone: string; open: string }[];
  rows: { Home: string; Flow: string; Spend: string; Machines: string; Aliases: string[]; Today: string; Week: string; Budget: string; NoCap: boolean; Woke: string }[];
}

export const OverviewKind = { Now: "now", Board: "board", Machines: "machines", Limits: "limits", Hub: "hub" } as const;
export const OverviewPage = { Head: "Head", Home: "HomePg", Now: "NowPg", Tab: "Tab", Days: "Days", Board: "BoardPg", Panel: "Panel", Limits: "LimitsPg", Hub: "HubPg", PFilter: "PFilter" } as const;
export const OverviewDerived = { Home: "home", Board: "board", Machines: "machines", Hub: "hub" } as const;
export const HomeTab = { Look: "look", Activity: "activity", Results: "results" } as const;
/** Need.kind values (obs_summary.go). */
export const NeedKind = { Held: "held", Question: "question", Stuck: "stuck", Failed: "failed", System: "system" } as const;
/** ProjectLine.project of the portfolio's total row. */
export const PORTFOLIO_ALL = "all";
/** Machine meter kinds (obs_machines_v2.go). */
export const MeterKind = { Meter: "meter", Bar: "bar" } as const;
/** BoardColumn.ID of the lane whose column is the reason (obs_board.go). */
export const BOARD_HELD = "held";
/** What a hub need's Open button opens (fork_derived_overview.go). */
export const HubOpen = { PR: "PR", Question: "question", Task: "task", Factory: "factory" } as const;
/** HubRow.State words. */
export const HubState = { Fresh: "", Stale: "stale" } as const;
