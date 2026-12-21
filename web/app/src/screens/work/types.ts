/** Upstream's Work page data as the page JSON carries it (go/internal/hm/obs_tasks.go, obs_goals.go, obs.go GoalLine). */

export interface UsageRead {
  age_sec: number;
  at: string;
  failed: boolean;
  incomplete: boolean;
  refreshing: boolean;
}

export interface TaskRow {
  key?: string;
  task: string;
  title?: string;
  goal?: string;
  project?: string;
  machine?: string;
  harness?: string;
  team?: string;
  state: string;
  note?: string;
  pr?: string;
  rounds: number;
  usd: number;
  cost_known: boolean;
  sessions: number;
  tokens: number;
  wall_sec: number;
  updated?: string;
}

export interface TaskHead {
  Label: string;
  Href: string;
  Num: boolean;
  Sort: string;
}

export interface TaskGroup {
  State: { ID: string; Label: string; Tone: string; Open: boolean };
  N: number;
  Rows: TaskRow[] | null;
}

export interface TasksTable {
  UsageRead: UsageRead;
  Label: string;
  Heads: TaskHead[] | null;
  Groups: TaskGroup[] | null;
  Total: number;
  Shown: number;
  More: string;
  MoreN: number;
  Sort: string;
  Desc: boolean;
  Investigate: boolean;
}

export interface TaskChip {
  Label: string;
  Href: string;
  Tone: string;
  N: number;
  On: boolean;
}

export interface HiddenKV {
  K: string;
  V: string;
}

export interface TasksPage extends TasksTable {
  Any: boolean;
  Chips: TaskChip[] | null;
  Status: string;
  Goal: string;
  Query: string;
  Goals: string[] | null;
  FilterN: number;
  Filtered: boolean;
  Clear: string;
  Search: HiddenKV[] | null;
  Popover: HiddenKV[] | null;
}

export interface GoalRow {
  id: string;
  title?: string;
  project?: string;
  status: string;
  priority?: number;
  tasks: number;
  merged: number;
  active: number;
  queued: number;
  failed: number;
  usd: number;
  tokens: number;
  needs_you: number;
  criteria: number;
  criteria_met: number;
  last?: string;
  done: boolean;
}

export interface GoalsPage {
  Any: boolean;
  Chips: TaskChip[] | null;
  Show: string;
  Open: GoalRow[] | null;
  Done: GoalRow[] | null;
  ShowOpen: boolean;
  ShowDone: boolean;
  TasksHref: string;
}

export interface GoalCrit {
  N: number;
  Text: string;
  Met: boolean;
  Tagged: boolean;
  Tasks: string[] | null;
}

export interface GoalBlock {
  Kind: string;
  Task: string;
  Href: string;
  Text: string;
  Since: string;
  InvestigateHref: string;
}

export interface GoalCount {
  Name: string;
  N: number;
}

export interface GoalPage extends GoalRow {
  Known: boolean;
  Intent: string[] | null;
  Criteria: GoalCrit[] | null;
  Blocking: GoalBlock[] | null;
  Table: TasksTable;
  Median: string;
  Timed: number;
  Created: string;
  Machines: GoalCount[] | null;
  Teams: GoalCount[] | null;
  TasksHref: string;
  ProjectHref: string;
}

export interface GoalLine {
  goal: string;
  title?: string;
  tasks: number;
  merged: number;
  active: number;
  failed: number;
  usd: number;
  rounds: number;
}

/** A cell as work-task-table writes it: text and its span's tone. */
export interface Cell {
  text: string;
  tone: string;
}

/** derived.tasks_table (go/internal/hm/fork_derived.go forkTableView): rows' extras by group and index. */
export interface RowExtra {
  href: string;
  goal_href: string;
  investigate_href: string;
  history_href: string;
  state_label: string;
  tone: string;
  pr_num: string;
  cost: Cell;
  tokens: Cell;
}

export interface TableDerived {
  pending: boolean;
  cols: number;
  groups: RowExtra[][];
}

export interface GoalExtra {
  href: string;
  has_prio: boolean;
  tagged: boolean;
  cost_text: string;
  state_label: string;
  tone: string;
}

export interface GoalsDerived {
  open: GoalExtra[];
  done: GoalExtra[];
}

export interface GoalDerived extends GoalExtra {
  head_word: string;
  head_tone: string;
  cost: string;
  tokens: string;
}

export interface ProjectDerived {
  href: string[];
  cost: string[];
  machines: string[];
}

/** derived keys of the Work pages. */
export const WorkDerived = { Table: "tasks_table", Goals: "goals", Goal: "goal", Project: "project" } as const;

/** Page keys of the Work pages. */
export const WorkPage = { Tasks: "TasksPg", Goals: "GoalsPg", Goal: "GoalPg", Lines: "Goals", Project: "Project" } as const;

/** Envelope kinds (upstream's obsPage.Kind; the goal page shares "goals" with the index). */
export const WorkKind = { Tasks: "tasks", Goals: "goals", Project: "project" } as const;

/** Upstream's chip tone of what waits for the reader. */
export const TONE_YOU = "you";
