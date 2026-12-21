import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import * as router from "../../router.ts";
import { screens } from "../../screens/registry.ts";
import { WorkText } from "../../screens/work/text.ts";
import { WorkDerived, WorkKind, WorkPage, type TableDerived, type TasksPage } from "../../screens/work/types.ts";
import { Fixture } from "./fixtures.ts";

const Tasks = screens[WorkKind.Tasks]!;
const GITHUB_PR = "https://github.com/zz-test/www/pull/7";

function page(env: ReturnType<typeof Fixture.tasks>) {
  return env.page[WorkPage.Tasks] as TasksPage;
}

describe("Tasks screen", () => {
  afterEach(() => vi.restoreAllMocks());

  it("shows the lede, the status chips and the count", () => {
    render(<Tasks env={Fixture.tasks()} />);
    expect(screen.getByText(`${WorkText.LedeLatest} ${WorkText.LedeTail}`)).toBeTruthy();
    const chips = screen.getByRole("navigation", { name: WorkText.StatusChips });
    expect((within(chips).getByRole("link", { name: "All 6" }))?.getAttribute("aria-current")).toBe("true");
    expect((within(chips).getByRole("link", { name: "Waiting on you 2" }))?.getAttribute("href")).toBe("/tasks?status=waiting");
    expect(screen.getByRole("heading", { name: `${WorkText.Tasks} 6` })).toBeTruthy();
  });

  it("draws the server's heads, sort and groups", () => {
    render(<Tasks env={Fixture.tasks()} />);
    const table = screen.getByRole("table", { name: "tasks" });
    const heads = within(within(table).getAllByRole("row")[0]!).getAllByRole("columnheader");
    expect(heads.map((h) => h.textContent)).toEqual([WorkText.State, "ID", "Title", "Goal", "Project", "Machine", "PR", "Rounds", "Cost", "Tokens", "Wall time", "Updated"]);
    expect((within(table).getByRole("columnheader", { name: "Updated" }))?.getAttribute("aria-sort")).toBe("descending");
    expect((within(table).getByRole("link", { name: "Cost" }))?.getAttribute("href")).toBe("/tasks?dir=desc&sort=cost");
    expect(within(table).getByRole("columnheader", { name: "Latest activity 6" })).toBeTruthy();
  });

  it("fills a row from the page row and its derived extras", () => {
    render(<Tasks env={Fixture.tasks()} />);
    const row = screen.getByRole("link", { name: "T-4" }).closest("tr")!;
    expect((screen.getByRole("link", { name: "T-4" }))?.getAttribute("href")).toBe("/task?k=box-a%2FT-4");
    expect(within(row).getByText("Waiting on you")).toBeTruthy();
    expect((within(row).getByRole("link", { name: "#7" }))?.getAttribute("href")).toBe(GITHUB_PR);
    expect((within(row).getByRole("link", { name: WorkText.PromptsActions }))?.getAttribute("href")).toBe("/task?k=box-a%2FT-4&view=history#steps");
    expect((within(row).getByRole("link", { name: "G-1" }))?.getAttribute("href")).toBe("/goal?g=G-1");
    expect(within(row).getAllByText(WorkText.None)).toHaveLength(2); // cost and tokens: no session ran
    const queued = screen.getByText("T-9").closest("tr")!;
    expect(within(queued).getByText(WorkText.NotStarted)).toBeTruthy();
    expect(within(queued).getByText("Write the sign-in docs")).toBeTruthy();
  });

  it("investigate mode links each task to its investigate view", () => {
    const env = Fixture.tasks();
    page(env).Investigate = true;
    render(<Tasks env={env} />);
    expect(screen.getByRole("heading", { name: `${WorkText.RunsToInvestigate} 6` })).toBeTruthy();
    expect((screen.getByRole("link", { name: "T-1" }))?.getAttribute("href")).toBe("/task?k=box-a%2FT-1&view=investigate");
  });

  it("the filters form navigates inside the app with the chosen goal", () => {
    const nav = vi.spyOn(router, "navigate").mockImplementation(() => {});
    render(<Tasks env={Fixture.tasks()} />);
    const form = screen.getByRole("form", { name: WorkText.Filters });
    fireEvent.change(within(form).getByLabelText(WorkText.Goal), { target: { value: "G-1" } });
    fireEvent.submit(form);
    expect(nav).toHaveBeenCalledTimes(1);
    const [href] = nav.mock.calls[0]!;
    expect(new URL(href, location.origin).pathname).toBe("/tasks");
    expect(new URL(href, location.origin).searchParams.get("g")).toBe("G-1");
  });

  it("the search submits as the q query inside the app", () => {
    const nav = vi.spyOn(router, "navigate").mockImplementation(() => {});
    render(<Tasks env={Fixture.tasks()} />);
    const form = screen.getByRole("search", { name: WorkText.SearchTasks });
    fireEvent.change(within(form).getByLabelText(WorkText.Search), { target: { value: "passkey" } });
    fireEvent.submit(form);
    expect(nav.mock.calls[0]?.[0]).toBe("/tasks?q=passkey");
  });

  it("show more links the server's next page", () => {
    const env = Fixture.tasks();
    Object.assign(page(env), { More: "/tasks?limit=100", MoreN: 50, Shown: 50, Total: 100 });
    render(<Tasks env={env} />);
    expect(screen.getByRole("link", { name: WorkText.ShowMore(50) }).getAttribute("href")).toBe("/tasks?limit=100");
    expect(screen.getByText(WorkText.MoreNote(50, 100), { exact: false })).toBeTruthy();
  });

  it("no task at all shows the empty box with the setup guide", () => {
    const env = Fixture.tasks();
    page(env).Any = false;
    render(<Tasks env={env} />);
    const box = screen.getByRole("status");
    expect(within(box).getByText(WorkText.NoTask)).toBeTruthy();
    expect((within(box).getByRole("link", { name: WorkText.SetupGuide }))?.getAttribute("href")).toBe(WorkText.SetupGuideHref);
  });

  it("no match names the search and links Clear", () => {
    const env = Fixture.tasks();
    Object.assign(page(env), { Total: 0, Query: "zzz", Filtered: true, Clear: "/tasks" });
    render(<Tasks env={env} />);
    const status = screen.getByRole("status");
    expect((status)?.textContent).toContain(WorkText.NoMatch("zzz"));
    expect((within(status).getByRole("link", { name: WorkText.ClearFilters }))?.getAttribute("href")).toBe("/tasks");
  });

  it("extras that do not match the rows fail loudly", () => {
    const env = Fixture.tasks();
    (env.derived[WorkDerived.Table] as TableDerived).groups[0]!.pop();
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect(() => render(<Tasks env={env} />)).toThrow(/derived tasks_table/);
  });
});
