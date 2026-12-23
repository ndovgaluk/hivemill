/** Words of upstream's page.html filters block and of the shared screen pieces, as constants. */
export const FilterText = {
  Summary: "Filters",
  Range: "Range",
  RangeOption: (d: number) => `Last ${d} days`,
  Presets: "Date range presets",
  From: "From",
  To: "To",
  RangeHelp: "Custom dates include both days (UTC), up to 366 days. A preset clears the dates.",
  Machine: "Machine",
  AllMachines: "All machines",
  Harness: "Harness",
  AllHarnesses: "All harnesses",
  Reset: "Reset",
  Apply: "Apply",
  ScopeHint: "Choose a project in the scope menu above navigation.",
} as const;

/** Field names of the filters form (page.html). */
export const FilterField = { Days: "days", From: "from", To: "to", Machine: "machine", Harness: "harness" } as const;

export const TableText = { ShowMore: "Show more", Empty: "Nothing here", Copy: "Copy", Copied: "Copied" } as const;

/** Upstream's tone words (needClass, outcomeClass, StateTone): ok, warn, bad, you (waits for the reader); "" is plain. */
export const Tone = { Ok: "ok", Warn: "warn", Bad: "bad", Muted: "muted", You: "you", Info: "info", None: "" } as const;
export type ToneName = (typeof Tone)[keyof typeof Tone];

/** HM-169: the one state-to-colour table, for a state the server sends without a tone (a server tone always wins).
 *  Keys are lower-case state words; a phrase is looked up whole, then by its first word. A state not here is neutral:
 *  add it when it shows up. */
const STATE_WORDS: Record<Exclude<ToneName, typeof Tone.None>, readonly string[]> = {
  [Tone.Info]: ["active", "running", "in progress", "building", "reviewing", "in review", "spawning", "live", "starting",
    "merging", "gating", "landing", "linking", "reporting", "closing", "announcing", "fixing", "to build", "in ci", "working"],
  [Tone.Ok]: ["done", "merged", "passed", "pass", "success", "healthy", "online", "green", "reviewed", "built", "ok", "on", "set", "in use", "achieved"],
  [Tone.Warn]: ["waiting", "queued", "held", "paused", "pending", "retrying", "stale", "waiting for a reviewer", "missing"],
  [Tone.Bad]: ["failed", "fail", "rejected", "blocked", "stopped", "error", "offline", "red", "stuck", "stuck at the fix round limit"],
  [Tone.Muted]: ["idle", "closed", "cancelled", "draft", "none", "unknown", "off", "not set", "open"],
  [Tone.You]: ["waits for you", "needs you"],
};

export const STATE_TONE: ReadonlyMap<string, ToneName> = new Map(
  Object.entries(STATE_WORDS).flatMap(([tone, words]) => words.map((w) => [w, tone as ToneName] as const)),
);

/** The tone of a state word from STATE_TONE, case-insensitive; neutral when unknown. */
export function stateTone(state: string): ToneName {
  const w = state.trim().toLowerCase();
  return STATE_TONE.get(w) ?? STATE_TONE.get(w.split(/\s+/)[0] ?? "") ?? Tone.None;
}

/** The Taskosaur chips and card (TsrChip.tsx, HM-107). */
export const TsrText = {
  Label: "TSR",
  Card: "Taskosaur",
  Story: "Story",
  Children: "Child tasks",
  NoChildren: "No child task is linked yet.",
  NoAddress: "Set the Taskosaur web address (config tsr_web_url) to open the keys in Taskosaur.",
  Rounds: "Fix rounds per child come with the story engine.",
} as const;
