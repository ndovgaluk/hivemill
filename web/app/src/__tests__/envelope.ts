import type { Envelope } from "../api.ts";
import { NavCurrent } from "../constants.ts";

export const Kind = { Tasks: "work-tasks", Goals: "work-goals", Unknown: "no-such-kind" } as const;
export const Path = { Tasks: "/tasks", Goals: "/goals" } as const;

/** A small envelope as the server would answer it. */
export function envelope(kind: string, path: string, title: string): Envelope {
  return {
    api: 1,
    kind,
    path,
    title,
    crumbs: [],
    now: "2026-12-21T12:00:00+01:00",
    tz_offset_min: 60,
    signed: false,
    page: {},
    derived: { shell: { scope_label: "This factory", home: "/", reload: `${path}?refresh=1`, waits: "", usage_note: "" } },
    nav: {
      primary: [
        { Label: "Home", Href: "/", Icon: "home", Current: "" },
        { Label: "Work", Href: Path.Tasks, Icon: "tasks", Current: path === Path.Tasks ? NavCurrent.True : "" },
        { Label: "Insights", Href: "/flow", Icon: "flow", Current: "" },
        { Label: "Settings", Href: "/settings/limits", Icon: "limits", Current: "" },
      ],
      section: [{ Label: "Goals", Href: Path.Goals, Icon: "", Current: "" }],
      rail: null,
    },
  };
}

export function jsonResponse(body: unknown, status = 200, url = ""): Response {
  const res = new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
  Object.defineProperty(res, "url", { value: url });
  return res;
}
