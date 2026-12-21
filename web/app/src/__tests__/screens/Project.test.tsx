import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { WorkText } from "../../screens/work/text.ts";
import { WorkKind, WorkPage } from "../../screens/work/types.ts";
import { Fixture } from "./fixtures.ts";

const Project = screens[WorkKind.Project]!;

describe("Project screen", () => {
  it("lists the project's goals with the server's links, cost and machines", () => {
    render(<Project env={Fixture.project()} />);
    const table = screen.getByRole("table", { name: WorkText.ProjectGoalsTable });
    const row = within(table).getByRole("link", { name: "G-1" }).closest("tr")!;
    expect((within(table).getByRole("link", { name: "G-1" }))?.getAttribute("href")).toBe("/goal?g=G-1&p=www");
    expect(within(row).getAllByRole("cell").map((c) => c.textContent)).toEqual(["G-1", "Sign-in page", "5", "0", "3", "1", "$0.00", "1", "box-a"]);
  });

  it("a project without tasks says so", () => {
    const env = Fixture.project();
    env.page[WorkPage.Lines] = [];
    env.derived.project = { href: [], cost: [], machines: [] };
    render(<Project env={env} />);
    expect((screen.getByRole("status"))?.textContent).toContain(WorkText.NoTasks);
  });
});
