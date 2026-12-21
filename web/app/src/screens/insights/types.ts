import type { DayChart } from "../../components/charts/types.ts";

/** Upstream's kinds of the insights pages (fork_derived_insights.go obsKind*). */
export const InsightsKind = { Flow: "flow", Quality: "quality", Spend: "spend", Changelog: "changelog" } as const;
export const InsightsPage = { Flow: "FlowPg", Quality: "QualityPg", Spend: "SpendPg", Changes: "ChangesPg", PFilter: "PFilter", Days: "Days" } as const;
export const InsightsDerived = { Flow: "flow", Quality: "quality", Spend: "spend", Changelog: "changelog" } as const;
/** The values of the timing view's status filter (flow.html), and the stage everything else leaves out. */
export const FlowStatus = { All: "", Running: "running", Merged: "merged", Held: "held", Failed: "failed", Stuck: "stuck", Long: "long" } as const;
export const SpendBy = { Goal: "goal", Task: "task" } as const;
export const ChangeBy = { Date: "date", Goal: "goal" } as const;
export const FAIL_PREFIX = "FAIL";
/** QualityBounce.by_source keys, in the table's column order. */
export const REJECT_SOURCES = ["gate", "ci", "judge", "review"] as const;
export const MERGED = "merged";

export interface RangeView {
  period: string;
  text: string;
  custom: boolean;
  to: string;
  wider: number;
}
export interface Links {
  href: string;
  investigate_href: string;
}
export interface SortCol {
  Key: string;
  Label: string;
  Href: string;
  Aria: string;
  Num: boolean;
}
export interface DayCount {
  day: string;
  n: number;
}

export interface FlowTask {
  key: string;
  task: string;
  machine: string;
  project?: string;
  outcome: string;
  stage?: string;
  since?: string;
  age_sec?: number;
  seconds: Record<string, number>;
  total_sec: number;
  long_pct?: number;
  working_sec?: number;
  limit_sec?: number;
}
export interface FlowPage {
  days: number;
  stages: string[];
  tasks: FlowTask[] | null;
  stuck: FlowTask[] | null;
  long_working: FlowTask[] | null;
  stuck_after: string;
  merged_per_day: DayCount[];
  merged: number;
  banners: string[] | null;
  guard_blocks: Record<string, number>;
}
export interface FlowHistory {
  Tasks: FlowTask[] | null;
  Sort: string;
  Dir: string;
  Status: string;
  Stage: string;
  Page: number;
  Pages: number;
  Total: number;
  First: number;
  Last: number;
  Prev: string;
  Next: string;
  rows: Links[];
  cols: SortCol[];
  fields: { K: string; V: string }[];
  stages: string[];
  reset_href: string;
  wider_href: string;
  exceptions: boolean;
}
export interface FlowDerived {
  range: RangeView;
  timing: boolean;
  toggle_href: string;
  stuck: Links[];
  stuck_shown: number;
  stuck_all_href: string;
  long: Links[];
  long_shown: number;
  long_all_href: string;
  stage_totals: { Name: string; Seconds: number }[];
  board_href: string;
  wider_href: string;
  peak: DayCount;
  chart: DayChart | null;
  history: FlowHistory | null;
}

export interface QualityTile {
  label: string;
  value: string;
  sub?: string;
  delta?: string;
}
export interface QualityBounce {
  key: string;
  task: string;
  project: string;
  by_source: Record<string, number>;
  attempts: number;
  last: string;
  waste?: { usd: number }[];
}
export interface QualitySource {
  key: string;
  name: string;
  what: string;
  n: number;
  share_pct: number;
  waste_kind?: string;
  churn_findings: number;
  churn_usd: number;
}
export interface QualityProject {
  project: string;
  merged: number;
  first_try_pct: number | null;
  rejections: number;
  rejections_per_merged: number | null;
  ci_rounds_per_pr: number | null;
  median_to_merge_sec: number | null;
}
export interface WasteFinding {
  kind: string;
  subject: string;
  count: number;
  usd: number;
  since: string;
  hint: string;
  soft?: boolean;
}
export interface QualityPage {
  days: number;
  tiles: QualityTile[];
  bouncing: QualityBounce[] | null;
  sources: QualitySource[];
  rejections: number;
  weeks: DayCount[];
  projects: QualityProject[] | null;
  churn: WasteFinding[] | null;
  waste_at?: string;
}
export interface QualityDerived {
  range: RangeView;
  no_prev: boolean;
  gauge_pct: number | null;
  bouncing: (Links & { last_age: string; waste: string[] })[];
  chart: DayChart | null;
  week_peak: DayCount;
  week_total: number;
  cols: SortCol[];
  project_href: string[];
  churn: (Links & { kind: string; since: string })[];
  waste_age: string;
  waste_stale: boolean;
  board_href: string;
  spend_href: string;
  wider_href: string;
}

export interface SpendMeter {
  name: string;
  has_reading: boolean;
  value: number;
  max: number;
  text: string;
  word: string;
  state: string;
  ticks: { pct: number; label: string; full_stop: boolean }[] | null;
  reset?: string;
}
export interface SpendLimits {
  has_reading: boolean;
  age?: string;
  stale: boolean;
  five_hour: SpendMeter;
  seven_day: SpendMeter;
  halt_pct: number;
  halted: boolean;
  halt_since?: string;
  halt_until?: string;
  halt_at_pct?: number;
  override: boolean;
  override_pct?: number;
  override_until?: string;
  day_cap_on: boolean;
  day_ready: boolean;
  day_points: number;
  day_limit_points: number;
  day_problem?: string;
  has_day_cap: boolean;
  day_cap_usd: number;
  top_project?: string;
  day_cap: SpendMeter;
}
export interface SpendWaste {
  found: boolean;
  old: boolean;
  age?: string;
  window?: string;
  waste_usd: number;
  spend_usd: number;
  waste_pct: number;
  context: number;
  findings: WasteFinding[] | null;
}
export interface Polling {
  usd: number;
  requests: number;
  runs: number;
  sessions: number;
  unpriced_requests: number;
  tools: { tool: string; count: number; usd: number; share_pct: number; top_sessions: { session: string; task: string; role: string; usd: number }[] | null }[] | null;
}
export interface SpendDay {
  day: string;
  task: number;
  judge: number;
  planner: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}
export interface SpendRow {
  key: string;
  title?: string;
  project?: string;
  sessions: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  usd: number;
  cost_pending: number;
  merged_prs: number;
  per_merged_pr_usd: number;
}
export interface Tokens {
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}
export interface SpendPage {
  days: number;
  by: string;
  usd: number;
  cost_pending: number;
  unattributed_usd: number;
  unattributed_pct: number;
  unattributed_cost_pending: number;
  banners: string[] | null;
  daily: SpendDay[];
  rows: SpendRow[] | null;
  tokens: Tokens;
  project_model: { project: string; model: string; sessions: number; tokens: number; usd: number }[] | null;
  limits: SpendLimits | null;
  waste: SpendWaste | null;
  today_usd: number;
  merged_prs: number;
  per_merged_pr_usd: number;
  sessions: number;
  polling: Polling | null;
  polling_note?: string;
}
export interface SpendDerived {
  range: RangeView;
  pending: boolean;
  failed: boolean;
  takeaway: string;
  key: { Role: string; N: number; USD: number }[];
  chart: DayChart | null;
  token_takeaway: string;
  token_key: { Name: string; N: number; Tok: number }[];
  token_chart: DayChart | null;
  cache_share: string;
  group_label: string;
  groups: { by: string; label: string; href: string; current: boolean }[];
  per_merged: boolean;
  rows: (Links & { tokens: number; share: string })[];
  day_tokens: number[];
  day_usd: number[];
  waste: (Links & { kind: string })[];
  poll_top: { task_href: string; session_href: string }[][];
  polling_how: string;
  estimate_scope: string;
  today_cost: string;
  limits_href: string;
  wider_href: string;
  tick_x: string[][];
  waste_window_end: string;
}

export interface ChangeEntry {
  key: string;
  task: string;
  title?: string;
  goal?: string;
  project: string;
  machine: string;
}
export interface ChangelogPage {
  days: number;
  group: string;
  goal?: string;
  goals: { id: string; n: number }[] | null;
  total: number;
  groups: { id: string; head: string; sub?: string; entries: ChangeEntry[] }[] | null;
  shown: number;
  per_day: DayCount[];
}
export interface Chip {
  href: string;
  current: boolean;
}
export interface ChangelogDerived {
  range: RangeView;
  trend: string;
  peak_day: DayCount;
  peak_label: string;
  spark_label: string;
  cost: string;
  per_pr: string;
  bad_goal: string;
  by_date: Chip;
  by_goal: Chip;
  all_goals: Chip;
  goals: Chip[];
  goal_href: string;
  group_cost: string[];
  entries: (Links & { when: string; foreign: boolean; goal_href: string; pr_href: string; pr_n: string; cost: string })[][];
  more_href: string;
  more_n: number;
  wider_href: string;
}
