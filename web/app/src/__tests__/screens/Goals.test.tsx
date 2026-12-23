import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { WorkText } from "../../screens/work/text.ts";
import { WorkKind, WorkPage, type GoalsPage } from "../../screens/work/types.ts";
import { Fixture } from "./fixtures.ts";
import { TsrText } from "../../components/text.ts";
import { TSR_DERIVED, TsrKind } from "../../components/TsrChip.tsx";
import { STORY_RUN_DERIVED, StoryRunText, type StoryRun } from "../../flow/storyRun.ts";

const Goals = screens[WorkKind.Goals]!;

describe("Goals screen", () => {
  it("lists the open goals with progress, criteria and what waits", () => {
    render(<Goals env={Fixture.goals()} />);
    const open = screen.getByRole("region", { name: WorkText.OpenGoals });
    const row = within(open).getByRole("link", { name: "G-1" }).closest("tr")!;
    expect((within(open).getByRole("link", { name: "G-1" }))?.getAttribute("href")).toBe("/goal?g=G-1");
    for (const text of ["Sign-in page", WorkText.Priority(1), WorkText.Progress(0, 6), WorkText.CritMet(1, 2), WorkText.NeedsYou(2), "Active", "$0.00"]) {
      expect(within(row).getByText(text)).toBeTruthy();
    }
    expect(within(row).getByText(WorkText.Queued(1))).toBeTruthy();
    const done = screen.getByRole("region", { name: WorkText.DoneGoals });
    expect((within(done).getByRole("status"))?.textContent).toContain(WorkText.NoDone);
  });

  it("an empty open list under Needs you says so and links every goal", () => {
    const env = Fixture.goals();
    Object.assign(env.page[WorkPage.Goals] as GoalsPage, { Show: "needs", Open: [], ShowDone: false });
    render(<Goals env={env} />);
    const open = screen.getByRole("region", { name: WorkText.OpenGoals });
    expect((within(open).getByRole("status"))?.textContent).toContain(WorkText.NoOpenNeeds);
    expect((within(open).getByRole("link", { name: WorkText.ShowEveryGoal }))?.getAttribute("href")).toBe("/goals");
    expect(screen.queryByRole("region", { name: WorkText.DoneGoals })).toBeNull();
  });
});

describe("Goal screen (same kind, GoalPg set)", () => {
  it("says what waits, the counts and the facts line", () => {
    render(<Goals env={Fixture.goal()} />);
    const head = screen.getByRole("region", { name: WorkText.GoalLabel });
    expect(within(head).getByText("Waits for you.")).toBeTruthy();
    expect((head)?.textContent).toContain("0 of 6 tasks merged, 4 active, 1 queued, 1 failed. 2 things wait for you below.");
    expect((within(head).getByRole("link", { name: WorkText.OpenInTasks }))?.getAttribute("href")).toBe("/tasks?g=G-1");
    expect((within(head).getByRole("link", { name: "www" }))?.getAttribute("href")).toBe("/project?p=www");
    expect(within(head).getByText(WorkText.PriorityWord(1))).toBeTruthy();
  });

  it("lists what blocks it, the intent, the criteria and the tasks", () => {
    render(<Goals env={Fixture.goal()} />);
    const blocks = screen.getByRole("table", { name: WorkText.BlocksTable });
    expect(within(blocks).getAllByRole("row")).toHaveLength(4);
    expect(within(blocks).getByText("Ship with the old colours?")).toBeTruthy();
    expect(screen.getByText("No passwords are stored.")).toBeTruthy();
    const crit = screen.getByRole("table", { name: WorkText.CriteriaTable });
    const sc1 = within(crit).getByText(WorkText.CritN(1)).closest("tr")!;
    expect(within(sc1).getByText(WorkText.CritMetWord)).toBeTruthy();
    expect(within(crit).getByText(WorkText.CritNoTask)).toBeTruthy();
    const tasks = screen.getByRole("region", { name: WorkText.Tasks });
    expect(within(tasks).getByRole("columnheader", { name: "Waiting on you 2" })).toBeTruthy();
    expect(screen.getByText(WorkText.CountTasks("box-a", 5))).toBeTruthy();
    expect(screen.getByText(WorkText.NoTeam)).toBeTruthy();
  });
});

describe("Goal screen: Taskosaur", () => {
  it("Taskosaur card lists the story and each child", () => {
    const env = Fixture.goal();
    env.derived[TSR_DERIVED] = { web_url: "https://tsr.example.com", goals: { "G-1": [{ key: "DEV-1", kind: TsrKind.Story }] }, tasks: { "T-2": [{ key: "DEV-2", kind: TsrKind.Child }] } };
    render(<Goals env={env} />);
    const card = screen.getByRole("region", { name: TsrText.Card });
    expect(within(card).getByRole("link", { name: "DEV-1" })).toBeTruthy();
    const kid = within(card).getByRole("link", { name: "DEV-2" }).closest("li")!;
    expect(within(kid).getByText("T-2")).toBeTruthy();
    expect(within(card).queryByText(TsrText.NoAddress)).toBeNull();
  });

  it("a goal without links shows no card and no chip", () => {
    render(<Goals env={Fixture.goal()} />);
    expect(screen.queryByRole("region", { name: TsrText.Card })).toBeNull();
    expect(screen.queryByText(TsrText.Label)).toBeNull();
  });
});

describe("Goal screen: story run card (HM-146)", () => {
  const run: StoryRun = { story: "HM-1", workflow: "simple", ci: "local", ci_text: "no PR, the project's tests on this machine",
    state: "building", children: 2, reviewed: 1, open_incidents: 1 };

  it("shows the run's story, workflow, CI mode, state, progress and open incidents for an engine run", () => {
    const env = Fixture.goal();
    env.derived[STORY_RUN_DERIVED] = run;
    render(<Goals env={env} />);
    const card = screen.getByRole("region", { name: `${StoryRunText.Title} HM-1` });
    for (const text of [StoryRunText.Workflow("simple"), StoryRunText.Ci("local", run.ci_text), 
      StoryRunText.Reviewed(1, 2), StoryRunText.Incidents(1)]) expect(within(card).getByText(text)).toBeTruthy();
    expect(within(card).getAllByTestId("state-badge").map((b) => b.textContent)).toContain("building"); // HM-169: the run state is a badge
    expect(within(card).getByRole("link", { name: StoryRunText.ToFlow }).getAttribute("href")).toBe("#flow");
  });

  it("is absent for a plain goal", () => {
    render(<Goals env={Fixture.goal()} />);
    expect(screen.queryByRole("region", { name: new RegExp(StoryRunText.Title) })).toBeNull();
  });
});
