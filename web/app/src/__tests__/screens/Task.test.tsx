import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { TaskText } from "../../screens/task/text.ts";
import { TaskKind, type TaskActions } from "../../screens/task/types.ts";
import { Fixture } from "./fixtures.ts";

const Task = screens[TaskKind.Task]!;

/** Opens a lazy fold the way a click on its summary does. */
function open(summary: HTMLElement) {
  const d = summary.closest("details")!;
  d.open = true;
  fireEvent(d, new Event("toggle"));
}

describe("Task screen, Investigate (the default view)", () => {
  it("draws the lanes from the server's span geometry and links each span to its step", () => {
    render(<Task env={Fixture.task()} />);
    const build = screen.getByRole("group", { name: TaskText.LaneLabel("Build") });
    const spans = within(build).getAllByRole("link");
    expect(spans.map((a) => a.getAttribute("aria-label"))).toEqual(["Build · 1h 00m · attempt 1", "Build · 40m · attempt 2"]);
    const rects = build.querySelectorAll("rect");
    expect([rects[0]!.getAttribute("x"), rects[0]!.getAttribute("width"), rects[1]!.getAttribute("x"), rects[1]!.getAttribute("width")]).toEqual(["0", "500", "583", "333"]);
    expect(spans[0]!.getAttribute("href")).toBe("/task?k=box-a%2FT-5&step=1498e51bfb081bf947de5059&view=investigate#inspector");
  });

  it("lists the recorded steps, marks the selected one and shows its evidence", () => {
    render(<Task env={Fixture.task()} />);
    expect(screen.getByText(TaskText.StepsRange(1, 7, 7))).toBeTruthy();
    const current = screen.getAllByRole("link").find((a) => a.getAttribute("aria-current") === "true" && a.closest("ol"))!;
    expect(current.textContent).toContain("Gate blocked");
    const inspector = screen.getByRole("region", { name: TaskText.Inspector });
    expect(within(inspector).getByText("gate.blocked")).toBeTruthy();
    expect(within(inspector).getByRole("link", { name: TaskText.ReadTranscript }).getAttribute("href")).toBe("/session?s=s-task-5");
  });

  it("prices the sessions with the server's words and links the History view", () => {
    render(<Task env={Fixture.task()} />);
    expect(screen.getByText("$1.25 estimated · 16k tokens")).toBeTruthy();
    const tabs = screen.getByRole("navigation", { name: TaskText.Views });
    expect(within(tabs).getByRole("link", { name: TaskText.ViewInvestigate }).getAttribute("aria-current")).toBe("page");
    expect(within(tabs).getByRole("link", { name: TaskText.ViewHistory }).getAttribute("href")).toBe("/task?k=box-a%2FT-5&view=history");
  });

  it("a stale step link says the evidence is unavailable and substitutes nothing", () => {
    const env = Fixture.task();
    const inv = env.page.Investigation as { Missing: boolean; Selected: unknown };
    inv.Missing = true;
    inv.Selected = null;
    render(<Task env={env} />);
    expect(screen.getByText(TaskText.MissingH)).toBeTruthy();
    expect(screen.queryByText("gate.blocked")).toBeNull();
  });
});

describe("Task screen, History", () => {
  it("shows the phases with their time, cost and the current phase", () => {
    render(<Task env={Fixture.taskHistory()} />);
    const t = screen.getByRole("table", { name: TaskText.PhasesTable });
    const rows = within(t).getAllByRole("row").slice(1);
    expect(rows.map((r) => r.firstElementChild!.textContent)).toEqual(["Build", "Gate", "CI", "Judge", "Merge"]);
    expect(Array.from(rows[0]!.children).map((c) => c.textContent)).toEqual(["Build", "1h 40m", "", "$1.25", "1 session, 1 prompt sent."]);
    expect(rows[1]!.getAttribute("aria-current")).toBe("step");
    expect(rows[2]!.textContent).toContain(TaskText.NotReached);
  });

  it("opens the latest attempt and mounts a closed attempt and its prompt only when opened", () => {
    render(<Task env={Fixture.taskHistory()} />);
    expect(screen.getByRole("table", { name: TaskText.StepsOf(2) })).toBeTruthy();
    expect(screen.queryByRole("table", { name: TaskText.StepsOf(1) })).toBeNull();
    open(screen.getByText(TaskText.Attempt(1)));
    const steps = screen.getByRole("table", { name: TaskText.StepsOf(1) });
    expect(within(steps).getAllByRole("link", { name: TaskText.ReadTranscript })[0]!.getAttribute("href")).toBe("/session?s=s-task-5");
    const prompt = within(steps).getByText(TaskText.ShowPrompt(51, false));
    expect(screen.queryByText(/Keep <order> stable/)).toBeNull();
    open(prompt);
    expect(screen.getByText("Make the queue drain in order. Keep <order> stable.")).toBeTruthy();
    expect(screen.getByRole("link", { name: TaskText.InspectAttempt(1) }).getAttribute("href")).toBe("/task?k=box-a%2FT-5&step=1498e51bfb081bf947de5059&view=investigate");
  });

  it("lists the sessions with transcript links, cost and tokens", () => {
    render(<Task env={Fixture.taskHistory()} />);
    const t = screen.getByRole("table", { name: TaskText.SessionsTable });
    const row = within(t).getAllByRole("row")[1]!;
    expect(within(row).getByRole("link", { name: TaskText.ReadTranscriptShort }).getAttribute("href")).toBe("/session?s=s-task-5#transcript");
    expect(within(row).getByRole("link", { name: TaskText.ToolCalls }).getAttribute("href")).toBe("/session?s=s-task-5&view=tools#transcript");
    const cells = within(row).getAllByRole("cell").map((c) => c.textContent);
    expect(cells.slice(-3)).toEqual(["1h 04m", "$1.25", "16k"]);
  });

  it("keeps the raw events folded under Reference with the trace id", () => {
    render(<Task env={Fixture.taskHistory()} />);
    expect(screen.getByText("a51a0c8ff9b0390b2971f977cff2b25f")).toBeTruthy();
    expect(screen.queryByRole("table", { name: TaskText.EventsTable })).toBeNull();
    open(screen.getByText(TaskText.AllEvents(7)));
    const rows = within(screen.getByRole("table", { name: TaskText.EventsTable })).getAllByRole("row");
    expect(rows).toHaveLength(8);
    expect(rows[3]!.textContent).toContain("kind=first path=prompts/T-5/001-first.txt");
  });
});

describe("Task screen, decisions (read-only)", () => {
  it("shows an open question with the sign-in note and no controls when not signed in", () => {
    render(<Task env={Fixture.taskAsks()} />);
    const d = screen.getByRole("region", { name: TaskText.Decide });
    expect(within(d).getByText("Ship with the old colours?")).toBeTruthy();
    expect(within(d).getByText(TaskText.SignIn)).toBeTruthy();
    expect(within(d).queryByRole("textbox")).toBeNull();
  });

  it("draws the answer controls disabled when signed in", () => {
    const env = Fixture.taskAsks();
    (env.page.Decisions as TaskActions).Signed = true;
    render(<Task env={env} />);
    const d = screen.getByRole("region", { name: TaskText.Decide });
    expect(within(d).getByText(TaskText.WritesLater)).toBeTruthy();
    expect((within(d).getByRole("textbox", { name: TaskText.YourAnswer(1) }) as HTMLTextAreaElement).disabled).toBe(true);
    expect((within(d).getByRole("button", { name: TaskText.SendAnswer(false) }) as HTMLButtonElement).disabled).toBe(true);
  });

  it("a task from another machine's log says its texts stay there and its decisions belong to the origin", () => {
    render(<Task env={Fixture.taskForeign()} />);
    expect(screen.getByText(TaskText.NoTitleHere)).toBeTruthy();
    expect(screen.getByText(TaskText.ForeignHistory("box-b"))).toBeTruthy();
    expect(screen.getByText(/Decisions belong to the origin factory/)).toBeTruthy();
    expect(screen.getByText(TaskText.NoSession)).toBeTruthy();
  });
});
