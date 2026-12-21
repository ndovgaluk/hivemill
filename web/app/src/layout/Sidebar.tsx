import type { Envelope } from "../api.ts";
import { APP_NAME, NavCurrent, WORK_ICON } from "../constants.ts";
import { cn } from "@/lib/utils";
import { SidebarLists } from "./SidebarLists.tsx";

function withProject(name: string): string {
  const u = new URL(location.href);
  u.searchParams.set("project", name);
  return u.pathname + u.search;
}

/** The left rail: the factory's scope, the primary navigation (in the server's order) and the machine status. */
export function Sidebar({ env }: { env: Envelope }) {
  const rail = env.nav.rail;
  const shell = env.derived.shell;
  return (
    <aside className="w-60 shrink-0 border-r border-border bg-sidebar text-sidebar-foreground p-3 space-y-4">
      <div className="font-semibold">{APP_NAME}</div>
      {shell && (
        <details className="text-sm">
          <summary className="cursor-pointer">{shell.scope_label}</summary>
          <ul className="mt-2 space-y-1">
            {(rail?.Projects ?? []).map((p) => (
              <li key={p.Name}>
                <a href={withProject(p.Name)} className="hover:underline">
                  {p.Name} <span className="text-muted-foreground">{p.Open}</span>
                  {p.Waits && <span aria-label="waits for you"> ●</span>}
                </a>
              </li>
            ))}
            {(rail?.Peers ?? []).map((p) => (
              <li key={p.Href}>
                <a href={p.Href} className="hover:underline">
                  {p.Label}
                </a>{" "}
                <span className="text-muted-foreground">{p.Age}</span>
              </li>
            ))}
          </ul>
        </details>
      )}
      <nav aria-label="Console">
        <ul className="space-y-1">
          {(env.nav.primary ?? []).map((item) => (
            <li key={item.Label}>
              <a
                href={item.Href}
                aria-current={item.Current === NavCurrent.Page ? "page" : item.Current === NavCurrent.True ? "true" : undefined}
                className={cn("block rounded px-2 py-1 hover:bg-accent", item.Current && "bg-accent font-medium")}
              >
                {item.Label}
              </a>
              {item.Icon === WORK_ICON && env.nav.lists && (
                <div className="mt-2">
                  <SidebarLists lists={env.nav.lists} />
                </div>
              )}
            </li>
          ))}
        </ul>
      </nav>
      {rail && (rail.Machines?.length ?? 0) > 0 && (
        <details className="text-sm">
          <summary className="cursor-pointer">Machine status</summary>
          <ul className="mt-2 space-y-1">
            {(rail.Machines ?? []).map((m) => (
              <li key={m.name}>
                {m.label || m.name}: {m.down ? "down" : `${m.running} running, ${m.free_slots} free`}
              </li>
            ))}
          </ul>
          {rail.Cap > 0 && (
            <p className="mt-1">
              <progress max={rail.Cap} value={rail.Running} aria-label="Sessions against the cap" /> {rail.Running} of {rail.Cap}
            </p>
          )}
        </details>
      )}
    </aside>
  );
}
