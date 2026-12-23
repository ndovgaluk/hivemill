import { IdChip } from "../components/pieces.tsx";
import { useState, type ReactNode } from "react";
import { ChevronDown, ChevronUp, Minus, Plus } from "lucide-react";

import { HoldBadge, type HoldView } from "../components/Control.tsx";
import type { NavGroup, NavGroupLink, NavListGroup, NavListItem, NavLists } from "../api.ts";
import { cn } from "@/lib/utils";
import { DEFAULT_GLYPH, FILLED_GLYPH, GLYPH_PX, ICON_PX, ICON_STROKE, NAV_ICON, NavCls, STATUS_GLYPH, TONE_TEXT } from "./navStyle.ts";

/** localStorage keys of the lists' open state, as the Python line's theme.js named them. */
export const NavStore = {
  DoneGoals: "factory-nav-done-goals",
  DoneTasks: "factory-nav-done-tasks",
  TasksPanel: "factory-nav-tasks-panel",
  /** HM-155 scope 17: one key per sidebar group, the group's name after it */
  GroupPrefix: "factory-nav-group-",
} as const;

const OPEN = "1";
const SHUT = "0";

/** The words of main:web/html.py _nav_goals / _nav_tasks. */
export const NavText = {
  ShowDoneGoals: "Show done and stopped goals",
  HideDoneGoals: "Hide done and stopped goals",
  ShowDoneTasks: (n: number) => `Show the last ${n} finished tasks`,
  HideDoneTasks: "Hide finished tasks",
  ShowPanel: "Show tasks",
  HidePanel: "Hide tasks",
  More: (n: number, label: string) => `${n} ${label}`,
  Progress: (d: number, t: number) => `${d}/${t} tasks`,
  NoGoal: "no goal",
  Resize: "Resize sidebar",
  ShowGroup: (name: string) => `Show ${name}`,
  HideGroup: (name: string) => `Hide ${name}`,
} as const;

function stored(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function store(key: string, open: boolean) {
  try {
    localStorage.setItem(key, open ? OPEN : SHUT);
  } catch {
    // storage refused (private mode): the choice lasts for this page only
  }
}

/** A disclosure's open state: the stored choice, else the default; forced open while it holds the current item. */
function useOpen(key: string, fallback: boolean, force: boolean) {
  const [open, setOpen] = useState(() => {
    const s = stored(key);
    return s === null ? fallback : s === OPEN;
  });
  const set = (now: boolean) => {
    setOpen(now);
    store(key, now);
  };
  return { open: open || force, set };
}

/** An item of a sidebar group: its icon and label, highlighted when it is the page. */
export function NavLink({ link, className }: { link: NavGroupLink; className?: string }) {
  const Icon = NAV_ICON[link.key];
  return (
    <a href={link.href} aria-current={link.current ? "page" : undefined} className={cn(NavCls.Row, link.current && NavCls.RowCurrent, className)}>
      {Icon && <Icon aria-hidden="true" size={ICON_PX} strokeWidth={ICON_STROKE} className="shrink-0" />}
      <span className="truncate">{link.label}</span>
    </a>
  );
}

/** A button on a title row: the + or − of finished entries, or the chevron of the task panel. */
function RowButton({ open, show, hide, onClick, className, children }: { open: boolean; show: string; hide: string; onClick: () => void; className: string; children: ReactNode }) {
  return (
    <button type="button" aria-label={open ? hide : show} aria-expanded={open} onClick={onClick} className={className}>
      {children}
    </button>
  );
}

function Entry({ it, second, hold }: { it: NavListItem; second: ReactNode; hold?: HoldView }) {
  const Glyph = STATUS_GLYPH[it.status] ?? DEFAULT_GLYPH;
  return (
    <li>
      <a href={it.href} aria-label={hold ? `${it.aria}, ${hold.hold}` : it.aria} aria-current={it.current ? "page" : undefined} className={cn(NavCls.Entry, it.current && NavCls.EntryCurrent)}>
        <span className={NavCls.Line1}>
          <Glyph aria-hidden="true" size={GLYPH_PX} strokeWidth={2} className={cn("shrink-0 text-muted-foreground", TONE_TEXT[it.tone], FILLED_GLYPH.has(Glyph) && "fill-current stroke-sidebar")} />
          <IdChip id={it.id} copy={false} />
          <span className="min-w-0 truncate">{it.title}</span>
          <HoldBadge hold={hold} />
        </span>
        <span className={NavCls.Line2}>{second}</span>
      </a>
    </li>
  );
}

function GoalLine(it: NavListItem) {
  const d = it.done ?? 0;
  const t = it.total ?? 0;
  return (
    <>
      <span aria-hidden="true" className={NavCls.Meter}>
        <span className={NavCls.MeterFill} style={{ width: `${t ? (100 * d) / t : 0}%` }} />
      </span>
      {NavText.Progress(d, t)}
    </>
  );
}

function TaskLine(it: NavListItem) {
  return <>{it.goal || NavText.NoGoal}</>;
}

const folded = (g: NavListGroup) => [...(g.done ?? []), ...(g.stopped ?? [])];

/** The shown entries, the "N more" link and, while the + is open, the finished ones. */
function List({ g, line, open, holds }: { g: NavListGroup; line: (it: NavListItem) => ReactNode; open: boolean; holds?: Record<string, HoldView> }) {
  const shown = g.shown ?? [];
  const done = folded(g);
  if (!shown.length && !g.more && !(open && done.length)) return null;
  return (
    <ul className={NavCls.Sub}>
      {shown.map((it) => (
        <Entry key={it.id} it={it} second={line(it)} hold={holds?.[it.id]} />
      ))}
      {g.more > 0 && (
        <li>
          <a href={g.more_href} className={NavCls.Entry}>
            {NavText.More(g.more, g.more_label)}
          </a>
        </li>
      )}
      {open &&
        done.map((it) => (
          <Entry key={it.id} it={it} second={line(it)} hold={holds?.[it.id]} />
        ))}
    </ul>
  );
}

const PlusIcon = ({ open }: { open: boolean }) => (open ? <Minus aria-hidden="true" size={ICON_PX} /> : <Plus aria-hidden="true" size={ICON_PX} />);

/** The Goals item: its title row with the + at the right edge, then the active goals (HM-98 data, HM-155 layout). */
export function GoalsItem({ link, g, holds }: { link: NavGroupLink; g: NavListGroup; holds?: Record<string, HoldView> }) {
  const done = folded(g);
  const plus = useOpen(NavStore.DoneGoals, (g.shown ?? []).length === 0, done.some((x) => x.current));
  return (
    <li className="relative">
      <NavLink link={link} className={done.length > 0 ? NavCls.RowWithControls : undefined} />
      {done.length > 0 && (
        <RowButton open={plus.open} show={NavText.ShowDoneGoals} hide={NavText.HideDoneGoals} onClick={() => plus.set(!plus.open)} className={cn(NavCls.Plus, link.current && NavCls.OnCurrent)}>
          <PlusIcon open={plus.open} />
        </RowButton>
      )}
      <List g={g} line={GoalLine} open={plus.open} holds={holds} />
    </li>
  );
}

/** The Tasks item: the chevron right after the word folds the panel (closed by default), the + shows finished tasks. */
export function TasksItem({ link, lists }: { link: NavGroupLink; lists: NavLists }) {
  const t = lists.tasks;
  const done = t.done ?? [];
  const any = (t.shown?.length ?? 0) + done.length + t.more > 0;
  const panel = useOpen(NavStore.TasksPanel, false, [...(t.shown ?? []), ...done].some((x) => x.current));
  const plus = useOpen(NavStore.DoneTasks, false, done.some((x) => x.current));
  if (!any) return <li><NavLink link={link} /></li>;
  const fold = () => {
    panel.set(!panel.open);
    if (panel.open) plus.set(false); // folding the panel closes its + too, as theme.js did
  };
  return (
    <li className="relative">
      <NavLink link={link} className={NavCls.RowWithControls} />
      <RowButton open={panel.open} show={NavText.ShowPanel} hide={NavText.HidePanel} onClick={fold} className={cn(NavCls.Chevron, link.current && NavCls.OnCurrent)}>
        {panel.open ? <ChevronUp aria-hidden="true" size={ICON_PX} /> : <ChevronDown aria-hidden="true" size={ICON_PX} />}
      </RowButton>
      {panel.open && done.length > 0 && (
        <RowButton open={plus.open} show={NavText.ShowDoneTasks(done.length)} hide={NavText.HideDoneTasks} onClick={() => plus.set(!plus.open)} className={cn(NavCls.Plus, link.current && NavCls.OnCurrent)}>
          <PlusIcon open={plus.open} />
        </RowButton>
      )}
      {panel.open && <List g={t} line={TaskLine} open={plus.open} />}
    </li>
  );
}

/** One sidebar group (HM-155 scope 17): its heading folds the items; folded, only the current page's item stays. */
export function NavGroupBlock({ g, item }: { g: NavGroup; item: (link: NavGroupLink) => ReactNode }) {
  const { open, set } = useOpen(NavStore.GroupPrefix + g.name, true, false);
  const shown = open ? g.items : g.items.filter((l) => l.current);
  const Chevron = open ? ChevronUp : ChevronDown;
  return (
    <section aria-labelledby={`nav-${g.name}`}>
      <h2 id={`nav-${g.name}`} className={NavCls.Heading}>
        <button type="button" aria-expanded={open} aria-label={open ? NavText.HideGroup(g.name) : NavText.ShowGroup(g.name)} onClick={() => set(!open)} className={NavCls.HeadingButton}>
          {g.name}
          <Chevron aria-hidden="true" size={ICON_PX} />
        </button>
      </h2>
      <ul>{shown.map(item)}</ul>
    </section>
  );
}
