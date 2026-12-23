import type { Envelope } from "../api.ts";
import { FIELD } from "../components/Filters.tsx";
import { navigate } from "../router.ts";

/** DVDG-540: the query key of upstream's project scope (page.PFilter); every page and nav link already keeps it. */
export const PROJECT_PARAM = "project";
export const ProjectPickerText = { Label: "Project", All: "All projects" } as const;

interface ScopePage {
  Projects?: string[] | null;
  PFilter?: string;
}

/** The URL of this page in project p ("" = all): the page's other filters are dropped, as a new scope starts afresh. */
export function projectHref(path: string, p: string): string {
  return p ? `${path}?${new URLSearchParams({ [PROJECT_PARAM]: p })}` : path;
}

/** The header's project scope: All plus every project the factory reports, the current one selected. */
export function ProjectPicker({ env }: { env: Envelope }) {
  const pg = (env.page ?? {}) as ScopePage;
  const projects = pg.Projects ?? [];
  if (projects.length === 0) return null;
  const current = pg.PFilter && projects.includes(pg.PFilter) ? pg.PFilter : "";
  return (
    <label className="flex items-center gap-1 text-sm">
      <span className="text-muted-foreground">{ProjectPickerText.Label}</span>
      <select value={current} onChange={(e) => navigate(projectHref(env.path, e.target.value))} aria-label={ProjectPickerText.Label} className={FIELD}>
        <option value="">{ProjectPickerText.All}</option>
        {[...projects].sort().map((p) => (
          <option key={p} value={p}>
            {p}
          </option>
        ))}
      </select>
    </label>
  );
}
