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
export const Tone = { Ok: "ok", Warn: "warn", Bad: "bad", Muted: "muted", You: "you", None: "" } as const;
export type ToneName = (typeof Tone)[keyof typeof Tone];
