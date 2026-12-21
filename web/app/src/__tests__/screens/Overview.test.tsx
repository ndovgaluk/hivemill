import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { HubText, LimitsText, MachText } from "../../screens/overview/text.ts";
import { OverviewKind } from "../../screens/overview/types.ts";
import { Fixture } from "./fixtures.ts";

describe("Machines screen", () => {
  const Machines = screens[OverviewKind.Machines]!;
  it("spawn gate sentence and checks", () => {
    render(<Machines env={Fixture.machines()} />);
    const gate = screen.getByRole("region", { name: MachText.Gate });
    const rows = within(within(gate).getByRole("table", { name: MachText.Checks })).getAllByRole("row");
    expect(rows[1]!.textContent).toContain("Sessions working");
    expect(within(rows[1]!).getAllByRole("cell").map((c) => c.textContent)).toEqual(["0", "max_concurrent 2", "OK"]);
  });

  it("machine cards with meters", () => {
    render(<Machines env={Fixture.machines()} />);
    const mem = screen.getByRole("meter", { name: "Memory free on box-a: 8.0 GB free, OK" }) as HTMLMeterElement;
    expect([mem.value, mem.max, mem.low]).toEqual([8192, 8192, 1024]);
    expect(screen.getByRole("progressbar", { name: /Swap in use on box-a/ })).toBeTruthy();
  });

  it("agents table chips with counts, the current one marked", () => {
    render(<Machines env={Fixture.machines()} />);
    const chips = within(screen.getByRole("navigation", { name: MachText.AgentsShown })).getAllByRole("link");
    expect(chips.map((c) => [c.textContent, c.getAttribute("aria-current")])).toEqual([
      ["All 0", "true"],
      ["Live 0", null],
      ["Queued 0", null],
      ["Ended 0", null],
    ]);
    expect(screen.getByRole("link", { name: "See the board" }).getAttribute("href")).toBe("/board");
  });
});

describe("Limits screen", () => {
  const Limits = screens[OverviewKind.Limits]!;
  it("groups with their counts and each value against its default and command", () => {
    render(<Limits env={Fixture.limits()} />);
    const t = screen.getByRole("table", { name: LimitsText.Table("Money") });
    const row = within(t).getByRole("rowheader", { name: /^Cost cap per task/ }).closest("tr")!;
    expect(within(row).getAllByRole("cell").map((c) => c.textContent)).toEqual(["$5", "$5", "", "hivemill config task_budget_usd 5"]);
    expect(screen.getByRole("heading", { name: /^Money/ }).textContent).toMatch(/settings$/);
  });

  it("a changed setting is marked and counted", () => {
    const env = Fixture.limits();
    const g = (env.page.LimitsPg as { groups: { changed: number; name: string; limits: { changed: boolean; value: string }[] }[] }).groups[0]!;
    g.changed = 1;
    g.limits[1]!.changed = true;
    g.limits[1]!.value = "$9";
    render(<Limits env={env} />);
    const row = within(screen.getByRole("table", { name: LimitsText.Table("Money") })).getByRole("rowheader", { name: /^Cost cap per task/ }).closest("tr")!;
    expect(within(row).getAllByRole("cell")[0]!.textContent).toBe(`$9${LimitsText.ChangedMark}`);
    expect(within(screen.getByRole("navigation", { name: LimitsText.Groups })).getByText(LimitsText.Changed(1))).toBeTruthy();
  });
});

describe("Hub screen", () => {
  const Hub = screens[OverviewKind.Hub]!;
  it("factory rows with state, counts and links into each factory", () => {
    render(<Hub env={Fixture.hub()} />);
    const t = screen.getByRole("table", { name: HubText.Factories });
    const pilot = within(t).getByRole("link", { name: "Pilot" });
    expect(pilot.getAttribute("href")).toBe("http://peer.example/");
    const cells = within(pilot.closest("tr")!).getAllByRole("cell").map((c) => c.textContent);
    expect(cells.slice(1, 7)).toEqual(["fresh: answered 0s ago", "2", "0", "0", "1", "1"]);
    expect(cells.at(-1)).toBe(`1, ${HubText.Down(1)}`);
  });

  it("needs across factories with their factory, tone and Open link", () => {
    render(<Hub env={Fixture.hub()} />);
    expect(screen.getByText(HubText.Summary(3, 2))).toBeTruthy();
    const needs = within(screen.getByRole("list", { name: HubText.Attention })).getAllByRole("listitem");
    const peer = needs.find((n) => n.textContent?.includes("Pilot"))!;
    expect(within(peer).getByRole("link", { name: "T-9" }).getAttribute("href")).toBe("http://peer.example/task?k=m%2FT-9");
    expect(within(peer).getByRole("link", { name: HubText.Open("PR") }).getAttribute("href")).toBe("https://example.com/pr/9");
  });
});
