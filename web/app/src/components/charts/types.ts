/** derived's chart (fork_derived_insights.go forkChart): what barChart draws, after its skipped leading days. */
export interface ChartDay {
  day: string;
  vals: number[];
  tip: string;
  label: string;
}

export interface DayChart {
  name: string;
  days: ChartDay[];
  ticks: { v: number; label: string }[];
  top: number;
  peak: number;
  peak_label: string;
  skip: number;
  note: string;
}

/** One series of a chart: its name and its theme colour slot, in fixed order (never cycled). */
export interface Series {
  name: string;
}

/** The theme's chart colour variables, in series order (styles/common/theme.css). */
export const CHART_COLORS = ["var(--chart-1)", "var(--chart-2)", "var(--chart-3)", "var(--chart-4)", "var(--chart-5)"] as const;
export const CHART_SURFACE = "var(--card)";
export const CHART_MUTED = "var(--muted)";
export const CHART_INK = "var(--muted-foreground)";

/** barChart's geometry (obs_chart.go): 42px per tick step, at least 84px tall, 44px slots at most, 760px wide. */
export const ChartBox = { Full: 760, Top: 24, Bottom: 26, StepPx: 42, MinPlot: 84, SlotMax: 44, Char: 7, Radius: 4, Gap: 2 } as const;

export const ChartText = {
  Values: (name: string) => `${name} values`,
  Day: "day",
  Total: "total",
} as const;

export const REDUCED_MOTION = "(prefers-reduced-motion: reduce)";
