import { AlignLeft, Ban, ChartNoAxesColumn, Circle, CircleAlert, CircleCheck, CircleDot, Columns3, Cpu, Database, LayoutGrid, ListChecks, Settings, Target, type LucideIcon } from "lucide-react";

import { Tone } from "../components/text.ts";

/** Item keys of nav.groups (go/internal/hm/fork_nav_groups.go NavKey*). */
export const NavKey = {
  Home: "home",
  Goals: "goals",
  Tasks: "tasks",
  Board: "board",
  Flow: "flow",
  Quality: "quality",
  Spend: "spend",
  Changelog: "changelog",
  Machines: "machines",
  Settings: "settings",
} as const;

/** One line icon per item, in the shapes of main's _SVG16 (grid, target, list, columns, bars, check, db, lines, chip, gear). */
export const NAV_ICON: Record<string, LucideIcon> = {
  [NavKey.Home]: LayoutGrid,
  [NavKey.Goals]: Target,
  [NavKey.Tasks]: ListChecks,
  [NavKey.Board]: Columns3,
  [NavKey.Flow]: ChartNoAxesColumn,
  [NavKey.Quality]: CircleCheck,
  [NavKey.Spend]: Database,
  [NavKey.Changelog]: AlignLeft,
  [NavKey.Machines]: Cpu,
  [NavKey.Settings]: Settings,
};

/** A goal's status or a task's table state, as main's row_status glyphs: the shape alone tells the states apart. */
export const STATUS_GLYPH: Record<string, LucideIcon> = {
  done: CircleCheck,
  merged: CircleCheck,
  cancelled: Ban,
  stopped: Ban,
  failed: Ban,
  blocked: CircleAlert,
  held: CircleAlert,
  active: CircleDot,
  working: CircleDot,
  review: CircleDot,
  ci: CircleDot,
  merge: CircleDot,
  waiting: Circle,
};
export const DEFAULT_GLYPH = Circle;
/** Glyphs drawn filled, as main's gs-success disc: the disc in the tone colour, the check cut out in the sidebar's colour. */
export const FILLED_GLYPH = new Set<LucideIcon>([CircleCheck]);

/** The glyph's colour by tone. */
export const TONE_TEXT: Record<string, string> = { [Tone.Ok]: "text-[var(--success-solid)]", [Tone.Bad]: "text-red-600", [Tone.You]: "text-primary", [Tone.Warn]: "text-amber-500" };

export const ICON_PX = 16;
export const GLYPH_PX = 12;
export const ICON_STROKE = 1.5;

/** The sidebar's width: the limits, the default, a keyboard step, and the browser's copy when a save was refused. */
export const SidebarWidth = { Min: 200, Max: 480, Default: 240, Step: 16, SaveDelayMs: 500 } as const;
/** KeyboardEvent.key values the resize edge answers. */
export const ResizeKey = { Left: "ArrowLeft", Right: "ArrowRight", Home: "Home", End: "End" } as const;
export const WIDTH_STORAGE_KEY = "factory-nav-width";

/** Sizes and gaps of main's app.css lines 238-261, in one place: rows 30 px, headings 11 px, entries 12/16 px; HM-155 scope 15 raised them to
 * rows 32 px with 15 px text, headings 15 px bold (scope 16), entries 13/18 px with 12 px second lines. */
export const NavCls = {
  Aside: "relative shrink-0 border-r border-border bg-sidebar text-sidebar-foreground px-2 py-2 space-y-2 text-[15px]",
  Title: "px-3 font-semibold",
  Heading: "mt-1.5 mb-0.5 text-[15px] font-bold text-sidebar-heading", // HM-155 scope 18: 6 px above, 2 px below
  HeadingButton: "flex w-full items-center gap-1 rounded px-3 py-0.5 text-left hover:bg-accent focus-visible:outline-2 focus-visible:outline-ring",
  Row: "text-[inherit] no-underline hover:no-underline flex h-[32px] items-center gap-2.5 rounded px-3 text-[15px] hover:bg-accent focus-visible:outline-2 focus-visible:outline-ring",
  RowCurrent: "bg-[var(--info-bg)] text-[var(--info-fg)] font-medium hover:bg-[var(--info-bg)]", // HM-155 scope 19: main's .nav-item--active
  RowWithControls: "pr-10",
  Plus: "absolute right-1.5 top-0 flex h-[32px] w-7 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring",
  Chevron: "absolute left-[84px] top-0 flex h-[32px] w-7 items-center justify-center rounded text-muted-foreground hover:bg-accent hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring",
  /** HM-170 (owner): a button on the current (blue) row hovers a deeper blue, never a gray square */
  OnCurrent: "hover:bg-[var(--selected-hover)] hover:text-[var(--selected-hover-fg)]",
  Sub: "ml-[22px] mb-0.5 space-y-0.5",
  /** HM-155 scope 19: main's entry font (Inter), the selected entry in main's info tint, the progress in main's meter colours */
  Entry: "text-[inherit] no-underline hover:no-underline block rounded px-2 py-1 text-[13px] leading-[18px] [font-family:var(--font-main)] hover:bg-accent focus-visible:outline-2 focus-visible:outline-ring",
  EntryCurrent: "bg-[var(--info-bg)] text-[var(--info-fg)] hover:bg-[var(--info-bg)]",
  Line1: "flex min-w-0 items-center gap-1.5",
  Line2: "mt-0.5 flex items-center gap-1.5 pl-[18px] text-[12px] text-muted-foreground",
  Meter: "h-1.5 min-w-10 flex-1 overflow-hidden bg-[var(--meter-track)]",
  MeterFill: "block h-full bg-[var(--info-solid)]",
  Handle: "absolute -right-[3px] top-0 z-10 h-full w-1.5 cursor-col-resize touch-none hover:bg-ring/40 focus-visible:bg-ring/60 focus-visible:outline-none",
  Block: "text-[15px]",
  /** HM-155 scope 18: 6 px above Machine status; Tailwind v4's space-y puts the aside's 8 px on the element before */
  Nav: "!mb-1.5",
  BlockSummary: "flex h-[32px] cursor-pointer items-center rounded px-3 hover:bg-accent focus-visible:outline-2 focus-visible:outline-ring",
} as const;
