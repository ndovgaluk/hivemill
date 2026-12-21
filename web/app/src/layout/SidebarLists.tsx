import { useState, type ReactNode, type SyntheticEvent } from "react";

import type { NavListGroup, NavListItem, NavLists } from "../api.ts";
import { Tone } from "../components/text.ts";
import { cn } from "@/lib/utils";

/** localStorage keys of the lists' open state, as the Python line's theme.js named them. */
export const NavStore = {
  DoneGoals: "factory-nav-done-goals",
  DoneTasks: "factory-nav-done-tasks",
  TasksPanel: "factory-nav-tasks-panel",
} as const;

const OPEN = "1";
const SHUT = "0";

/** The words of main:web/html.py _nav_goals / _nav_tasks. */
export const NavText = {
  Goals: "Goals",
  Tasks: "Tasks",
  ShowDoneGoals: "Show done and stopped goals",
  HideDoneGoals: "Hide done and stopped goals",
  ShowDoneTasks: (n: number) => `Show the last ${n} finished tasks`,
  HideDoneTasks: "Hide finished tasks",
  ShowPanel: "Show tasks",
  HidePanel: "Hide tasks",
  More: (n: number, label: string) => `${n} ${label}`,
  Progress: (d: number, t: number) => `${d}/${t} tasks`,
  NoGoal: "no goal",
  Plus: "+",
  Minus: "−",
} as const;

const DOT: Record<string, string> = { [Tone.Ok]: "bg-green-600", [Tone.Bad]: "bg-red-600", [Tone.You]: "bg-primary", [Tone.Warn]: "bg-amber-500" };

function stored(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

/** A disclosure's open state: the stored choice, else the default; forced open while it holds the current item. */
function store(key: string, open: boolean) {
  try {
    localStorage.setItem(key, open ? OPEN : SHUT);
  } catch {
    // storage refused (private mode): the choice lasts for this page only
  }
}

function useOpen(key: string, fallback: boolean, force: boolean, after?: (open: boolean) => void) {
  const [open, setOpen] = useState(() => {
    const s = stored(key);
    return s === null ? fallback : s === OPEN;
  });
  const onToggle = (e: SyntheticEvent<HTMLDetailsElement>) => {
    const now = e.currentTarget.open;
    if (now === open) return;
    setOpen(now);
    store(key, now);
    after?.(now);
  };
  return { open: open || force, onToggle };
}

function Entry({ it, second }: { it: NavListItem; second: ReactNode }) {
  return (
    <li>
      <a
        href={it.href}
        aria-label={it.aria}
        aria-current={it.current ? "page" : undefined}
        className={cn("block rounded px-2 py-1 text-xs hover:bg-accent", it.current && "bg-accent font-medium")}
      >
        <span className="flex items-center gap-1">
          <span aria-hidden="true" className={cn("inline-block size-2 shrink-0 rounded-full bg-muted-foreground", DOT[it.tone])} title={it.label} />
          <span className="font-mono">{it.id}</span>
          <span className="truncate">{it.title}</span>
        </span>
        <span className="block pl-3 text-muted-foreground">{second}</span>
      </a>
    </li>
  );
}

function GoalLine(it: NavListItem) {
  const d = it.done ?? 0;
  const t = it.total ?? 0;
  return (
    <>
      <progress max={t || 1} value={d} aria-hidden="true" className="mr-1 h-1.5 w-12 align-middle" />
      {NavText.Progress(d, t)}
    </>
  );
}

function TaskLine(it: NavListItem) {
  return <>{it.goal || NavText.NoGoal}</>;
}

/** One list: shown entries, the "N more" link, and the finished ones behind a "+". */
function List({ g, line, storeKey, show, hide }: { g: NavListGroup; line: (it: NavListItem) => ReactNode; storeKey: string; show: string; hide: string }) {
  const shown = g.shown ?? [];
  const folded = [...(g.done ?? []), ...(g.stopped ?? [])];
  const plus = useOpen(storeKey, shown.length === 0, folded.some((x) => x.current));
  if (!shown.length && !folded.length) return null;
  return (
    <>
      {(shown.length > 0 || g.more > 0) && (
        <ul className="space-y-0.5">
          {shown.map((it) => (
            <Entry key={it.id} it={it} second={line(it)} />
          ))}
          {g.more > 0 && (
            <li>
              <a href={g.more_href} className="block px-2 py-1 text-xs underline">
                {NavText.More(g.more, g.more_label)}
              </a>
            </li>
          )}
        </ul>
      )}
      {folded.length > 0 && (
        <details open={plus.open} onToggle={plus.onToggle}>
          <summary aria-label={plus.open ? hide : show} aria-expanded={plus.open} className="cursor-pointer list-none px-2 text-xs">
            <span aria-hidden="true">{plus.open ? NavText.Minus : NavText.Plus}</span>
          </summary>
          <ul className="space-y-0.5">
            {folded.map((it) => (
              <Entry key={it.id} it={it} second={line(it)} />
            ))}
          </ul>
        </details>
      )}
    </>
  );
}

/** The fork's sidebar goals and tasks (HM-98; features F8, U1 of the Python line), from nav.lists. */
export function SidebarLists({ lists }: { lists: NavLists }) {
  const t = lists.tasks;
  const anyTask = (t.shown?.length ?? 0) + (t.done?.length ?? 0) + t.more > 0;
  // folding the panel closes its "+" too: stored shut, and the list drawn again so it reads that
  const [fold, setFold] = useState(0);
  const panel = useOpen(NavStore.TasksPanel, false, (t.shown ?? []).some((x) => x.current) || (t.done ?? []).some((x) => x.current), (open) => {
    if (open) return;
    store(NavStore.DoneTasks, false);
    setFold((n) => n + 1);
  });
  return (
    <div className="space-y-3 text-sm">
      <section aria-label={NavText.Goals}>
        <h2 className="px-2 text-xs font-semibold uppercase text-muted-foreground">
          <a href={lists.goals.more_href}>{NavText.Goals}</a>
        </h2>
        <List g={lists.goals} line={GoalLine} storeKey={NavStore.DoneGoals} show={NavText.ShowDoneGoals} hide={NavText.HideDoneGoals} />
      </section>
      {anyTask && (
        <section aria-label={NavText.Tasks}>
          <details open={panel.open} onToggle={panel.onToggle}>
            <summary aria-label={panel.open ? NavText.HidePanel : NavText.ShowPanel} aria-expanded={panel.open} className="cursor-pointer px-2 text-xs font-semibold uppercase text-muted-foreground">
              {NavText.Tasks}
            </summary>
            <List key={fold} g={t} line={TaskLine} storeKey={NavStore.DoneTasks} show={NavText.ShowDoneTasks(t.done?.length ?? 0)} hide={NavText.HideDoneTasks} />
          </details>
        </section>
      )}
    </div>
  );
}
