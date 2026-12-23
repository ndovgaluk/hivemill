import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from "react";

import type { Envelope, NavGroupLink } from "../api.ts";
import { controlOf } from "../components/Control.tsx";
import { APP_NAME, NavCurrent } from "../constants.ts";
import { submitForm, SubmitKind } from "../lib/submit.ts";
import { FORK_SETTINGS_PATH, FORK_SIDEBAR_WIDTH_KEY, ForkField } from "../screens/settings/types.ts";
import { cn } from "@/lib/utils";
import { NavCls, NavKey, ResizeKey, SidebarWidth, WIDTH_STORAGE_KEY } from "./navStyle.ts";
import { GoalsItem, NavGroupBlock, NavLink, NavText, TasksItem } from "./SidebarLists.tsx";

function withProject(name: string): string {
  const u = new URL(location.href);
  u.searchParams.set("project", name);
  return u.pathname + u.search;
}

const clamp = (w: number) => Math.min(SidebarWidth.Max, Math.max(SidebarWidth.Min, Math.round(w)));

/** The browser's own width: kept only after a refused save (HM-155 scope 8). */
function localWidth(): number | null {
  try {
    const n = Number(localStorage.getItem(WIDTH_STORAGE_KEY));
    return Number.isFinite(n) && n >= SidebarWidth.Min && n <= SidebarWidth.Max ? n : null;
  } catch {
    return null;
  }
}

function setLocalWidth(w: number | null) {
  try {
    if (w === null) localStorage.removeItem(WIDTH_STORAGE_KEY);
    else localStorage.setItem(WIDTH_STORAGE_KEY, String(w));
  } catch {
    // storage refused: the width lasts for this page
  }
}

/** The width, started from the factory setting, saved as that setting; signed out or refused, kept in this browser. */
function useWidth(env: Envelope) {
  const [width, setWidth] = useState(() => localWidth() ?? env.nav.width ?? SidebarWidth.Default);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);
  const save = async (w: number) => {
    if (!env.signed || !env.csrf) return setLocalWidth(w);
    const r = await submitForm(FORK_SETTINGS_PATH, [[ForkField.Key, FORK_SIDEBAR_WIDTH_KEY], [ForkField.Value, String(w)]], env.csrf);
    setLocalWidth(r.kind === SubmitKind.Saved ? null : w);
  };
  const saveSoon = (w: number) => {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void save(w), SidebarWidth.SaveDelayMs);
  };
  return { width, setWidth, save, saveSoon };
}

/** The 6 px edge that resizes the sidebar: drag, arrow keys, Home and End; a double click goes back to the default. */
function ResizeHandle({ w }: { w: ReturnType<typeof useWidth> }) {
  const drag = useRef<{ x: number; start: number; now: number } | null>(null);
  const down = (e: PointerEvent<HTMLDivElement>) => {
    e.preventDefault(); // no text selection while dragging
    try {
      e.currentTarget.setPointerCapture?.(e.pointerId); // keeps the drag when the pointer leaves the 6 px edge
    } catch {
      // no active pointer of that id (a synthetic event): drag without capture
    }
    drag.current = { x: e.clientX, start: w.width, now: w.width };
  };
  const move = (e: PointerEvent<HTMLDivElement>) => {
    if (!drag.current) return;
    drag.current.now = clamp(drag.current.start + e.clientX - drag.current.x);
    w.setWidth(drag.current.now);
  };
  const up = (e: PointerEvent<HTMLDivElement>) => {
    if (!drag.current) return;
    if (e.currentTarget.hasPointerCapture?.(e.pointerId)) e.currentTarget.releasePointerCapture(e.pointerId);
    const { start, now } = drag.current;
    drag.current = null;
    if (now !== start) void w.save(now);
  };
  const key = (e: KeyboardEvent<HTMLDivElement>) => {
    const next = ({ [ResizeKey.Left]: w.width - SidebarWidth.Step, [ResizeKey.Right]: w.width + SidebarWidth.Step, [ResizeKey.Home]: SidebarWidth.Min, [ResizeKey.End]: SidebarWidth.Max } as Record<string, number>)[e.key];
    if (next === undefined) return;
    e.preventDefault();
    w.setWidth(clamp(next));
    w.saveSoon(clamp(next));
  };
  return (
    <div
      role="separator"
      tabIndex={0}
      aria-label={NavText.Resize}
      aria-orientation="vertical"
      aria-valuenow={w.width}
      aria-valuemin={SidebarWidth.Min}
      aria-valuemax={SidebarWidth.Max}
      className={NavCls.Handle}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
      onKeyDown={key}
      onDoubleClick={() => {
        w.setWidth(SidebarWidth.Default);
        void w.save(SidebarWidth.Default);
      }}
    />
  );
}

/** The left rail: the factory's scope, the three headed groups (HM-155; upstream's flat list on the all-factories scope) and the machine status. */
export function Sidebar({ env }: { env: Envelope }) {
  const rail = env.nav.rail;
  const shell = env.derived.shell;
  const w = useWidth(env);
  const lists = env.nav.lists;
  const item = (link: NavGroupLink) => {
    if (link.key === NavKey.Goals && lists) return <GoalsItem key={link.key} link={link} g={lists.goals} holds={controlOf(env).holds} />;
    if (link.key === NavKey.Tasks && lists) return <TasksItem key={link.key} link={link} lists={lists} />;
    return (
      <li key={link.key}>
        <NavLink link={link} />
      </li>
    );
  };
  return (
    <aside className={NavCls.Aside} style={{ width: w.width }}>
      <div className={NavCls.Title}>{APP_NAME}</div>
      {shell && (
        <details className={NavCls.Block}>
          <summary className={NavCls.BlockSummary}>{shell.scope_label}</summary>
          <ul className="space-y-0.5 px-3">
            {(rail?.Projects ?? []).map((p) => (
              <li key={p.Name}>
                <a href={withProject(p.Name)}>
                  {p.Name} <span className="text-muted-foreground">{p.Open}</span>
                  {p.Waits && <span aria-label="waits for you"> ●</span>}
                </a>
              </li>
            ))}
            {(rail?.Peers ?? []).map((p) => (
              <li key={p.Href}>
                <a href={p.Href}>
                  {p.Label}
                </a>{" "}
                <span className="text-muted-foreground">{p.Age}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
      <nav aria-label="Console" className={NavCls.Nav}>
        {env.nav.groups?.length ? (
          env.nav.groups.map((g) => (
            <NavGroupBlock key={g.name} g={g} item={item} />
          ))
        ) : (
          <ul>
            {(env.nav.primary ?? []).map((it) => (
              <li key={it.Label}>
                <a
                  href={it.Href}
                  aria-current={it.Current === NavCurrent.Page ? "page" : it.Current === NavCurrent.True ? "true" : undefined}
                  className={cn(NavCls.Row, it.Current && NavCls.RowCurrent)}
                >
                  {it.Label}
                </a>
              </li>
            ))}
          </ul>
        )}
      </nav>
      {rail && (rail.Machines?.length ?? 0) > 0 && (
        <details className={NavCls.Block}>
          <summary className={NavCls.BlockSummary}>Machine status</summary>
          <ul className="space-y-0.5 px-3">
            {(rail.Machines ?? []).map((m) => (
              <li key={m.name}>
                {m.label || m.name}: {m.down ? "down" : `${m.running} running, ${m.free_slots} free`}
              </li>
            ))}
          </ul>
          {rail.Cap > 0 && (
            <p className="mt-1 px-3">
              <progress max={rail.Cap} value={rail.Running} aria-label="Sessions against the cap" /> {rail.Running} of {rail.Cap}
            </p>
          )}
        </details>
      )}
      <ResizeHandle w={w} />
    </aside>
  );
}
