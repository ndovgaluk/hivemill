import { render, screen, within } from "@testing-library/react";
import { afterAll, beforeAll, describe, expect, it, vi } from "vitest";

import type { DayChart } from "../../components/charts/types.ts";
import { ChartText, REDUCED_MOTION } from "../../components/charts/types.ts";
import { screens } from "../../screens/registry.ts";
import { ChangeText, FlowText, QualityText, SpendText } from "../../screens/insights/text.ts";
import { InsightsKind, type FlowPage, type SpendPage } from "../../screens/insights/types.ts";
import { Fixture } from "./fixtures.ts";

// jsdom never advances recharts' entry animation: the reader asks for reduced motion, so the bars draw at once.
const realMatch = window.matchMedia;
beforeAll(() => {
  window.matchMedia = vi.fn((q: string) => ({ matches: q === REDUCED_MOTION, media: q }) as MediaQueryList);
});
afterAll(() => {
  window.matchMedia = realMatch;
});

/** The bars recharts draws for one series: one path per day with a value above zero. */
function bars(region: HTMLElement, i = 0) {
  return region.querySelectorAll(".recharts-bar")[i]!.querySelectorAll(".recharts-bar-rectangle path");
}

function chartOf(env: ReturnType<typeof Fixture.flow>, key: string, c = "chart") {
  return (env.derived[key] as Record<string, DayChart>)[c]!;
}

/** The chart's day slots: one per drawn day, zero days included. */
function slots(region: HTMLElement) {
  return region.querySelectorAll(".recharts-bar")[0]!.querySelectorAll(".recharts-bar-rectangle").length;
}

/** The chart's text alternative: a table with one row per drawn day and the same values. */
function summaryRows(name: string) {
  const t = screen.getByRole("table", { name: ChartText.Values(name) });
  return within(t)
    .getAllByRole("row")
    .slice(1)
    .map((r) => [...r.children].map((c) => c.textContent));
}

describe("Flow screen", () => {
  const Flow = screens[InsightsKind.Flow]!;

  it("stage columns and stuck list", () => {
    render(<Flow env={Fixture.flow()} />);
    const stages = screen.getByRole("table", { name: FlowText.Stages });
    expect(within(stages).getAllByRole("rowheader").map((r) => r.textContent)).toEqual(["dispatched", "gate", "ci", "judge", "merge", "held"]);
    expect(screen.getAllByRole("region", { name: FlowText.Stuck })[0]!.textContent).toContain(FlowText.NoStuck("dispatched 2h 00m, gate 15m, ci 45m, judge 15m, merge 2h 00m"));
  });

  it("stuck tasks show their stage wait, five at most with a link to all", () => {
    const env = Fixture.flow();
    const f = env.page.FlowPg as FlowPage;
    const t = f.tasks![0]!;
    f.stuck = Array.from({ length: 6 }, (_, i) => ({ ...t, key: `k${i}`, task: `T-${i}`, age_sec: 7200, stage: "ci" }));
    (env.derived.flow as { stuck: unknown[]; stuck_shown: number }).stuck = f.stuck.slice(0, 5).map((s) => ({ href: `/task?k=${s.key}`, investigate_href: "" }));
    (env.derived.flow as { stuck_shown: number }).stuck_shown = 5;
    render(<Flow env={env} />);
    expect(within(screen.getByRole("table", { name: FlowText.Stuck })).getAllByRole("row")).toHaveLength(6);
    expect(screen.getByRole("link", { name: FlowText.StuckAll(6) }).getAttribute("href")).toBe("/flow?dir=desc&sort=total&status=stuck&view=timing");
  });

  it("timing view table with sort heads and paging", () => {
    render(<Flow env={Fixture.flowTiming()} />);
    const t = screen.getByRole("table", { name: FlowText.Timing });
    const heads = within(t).getAllByRole("columnheader");
    expect(heads.map((h) => h.textContent)).toEqual(["task", "machine", "outcome", "dispatched", "gate", "ci", "judge", "merge", "held", "total"]);
    const total = heads.at(-1)!;
    expect([total.getAttribute("aria-sort"), within(total).getByRole("link").getAttribute("href")]).toEqual(["ascending", "/flow?dir=desc&sort=total&view=timing"]);
    expect(within(t).getAllByRole("row")).toHaveLength(8);
    expect(screen.getAllByRole("navigation", { name: FlowText.Pages })[0]!.textContent).toBe(FlowText.PageLine(1, 7, 7, 1, 1));
  });

  it("merged per day chart gets one bar per day of the data", () => {
    const env = Fixture.flow();
    const c = chartOf(env, "flow");
    render(<Flow env={env} />);
    const region = screen.getByRole("region", { name: "merged PRs chart" });
    expect(slots(region)).toBe(c.days.length);
    expect(bars(region)).toHaveLength(c.days.filter((d) => d.vals[0]! > 0).length);
    expect(c.days).toHaveLength(14);
    const rows = summaryRows("merged PRs");
    expect(rows).toHaveLength(14);
    expect(rows.reduce((a, r) => a + Number(r[1]), 0)).toBe(6);
    expect(region.querySelector(".recharts-reference-dot text")?.textContent).toBe(c.peak_label);
    expect(screen.getByText(c.note)).toBeTruthy();
  });

  it("banners", () => {
    render(<Flow env={Fixture.flow()} />);
    expect(screen.getByText("4 of 7 PRs (57%) needed 2+ review rounds.")).toBeTruthy();
  });
});

describe("Quality screen", () => {
  const Quality = screens[InsightsKind.Quality]!;

  it("tiles with value and delta", () => {
    render(<Quality env={Fixture.quality()} />);
    const figs = screen.getByRole("region", { name: QualityText.Figures });
    expect(within(figs).getByRole("img", { name: QualityText.GaugeLabel(67) })).toBeTruthy();
    expect(within(figs).getByText("Dispatch to merge, median").nextElementSibling?.textContent).toMatch(/^5h 02m/);
    expect(within(figs).getByText("Red CI rounds per merged PR").nextElementSibling?.textContent).toContain("1 red round across 6 merged PRs");
  });

  it("bouncing table", () => {
    render(<Quality env={Fixture.quality()} />);
    const row = within(screen.getByRole("table", { name: QualityText.Bouncing })).getAllByRole("row")[1]!;
    expect([...row.children].map((c) => c.textContent)).toEqual(["T-107" + QualityText.Investigate, "demo-app", "2", "2", "0", "1", "1", QualityText.Ago("21h 55m"), QualityText.None]);
  });

  it("weekly rejections chart", () => {
    const env = Fixture.quality();
    const c = chartOf(env, "quality");
    render(<Quality env={env} />);
    const region = screen.getByRole("region", { name: "rejections per week chart" });
    expect(slots(region)).toBe(c.days.length);
    expect(bars(region)).toHaveLength(c.days.filter((d) => d.vals[0]! > 0).length);
    expect(summaryRows("rejections per week").reduce((a, r) => a + Number(r[1]), 0)).toBe(15);
    expect(screen.getByText(QualityText.WeeksLine(11, "5 Jan"))).toBeTruthy();
  });

  it("projects table sort", () => {
    render(<Quality env={Fixture.quality()} />);
    const t = screen.getByRole("table", { name: QualityText.ByProject });
    const merged = within(t).getByRole("columnheader", { name: "merged" });
    expect([merged.getAttribute("aria-sort"), within(merged).getByRole("link").getAttribute("href")]).toEqual(["descending", "/quality?dir=asc&sort=merged#q-projects"]);
    expect([...within(t).getAllByRole("row")[1]!.children].map((c) => c.textContent)).toEqual(["demo-app", "6", "67%", "11", "1.83", "0.17", "5h 02m"]);
  });
});

describe("Spend screen", () => {
  const Spend = screens[InsightsKind.Spend]!;

  it("totals and unattributed share", () => {
    render(<Spend env={Fixture.spend()} />);
    const totals = screen.getByRole("region", { name: SpendText.Totals });
    expect(within(totals).getByText(SpendText.CostIn(30)).nextElementSibling?.textContent).toBe(`$25.80 ${SpendText.Pending(1)}`);
    expect(within(totals).getByText(SpendText.PerPR).nextElementSibling?.textContent).toBe("$4.30 6 merged");
    expect(screen.getByText(/Sessions that belong to no task cost/).textContent).toContain("$3.70, 14.3% of the total");
  });

  it("group-by switch", () => {
    render(<Spend env={Fixture.spendTask()} />);
    const g = screen.getByRole("group", { name: SpendText.GroupBy });
    const links = within(g).getAllByRole("link");
    expect(links.map((a) => [a.textContent, a.getAttribute("aria-current")])).toEqual([
      ["goal", null],
      ["task", "true"],
      ["agent role", null],
      ["model", null],
      ["machine", null],
      ["project", null],
    ]);
    const t = screen.getByRole("table", { name: SpendText.GroupsTitle("task") });
    expect(within(t).getAllByRole("link", { name: "box-b/T-104" })[0]!.getAttribute("href")).toBe("/task?k=box-b%2FT-104");
  });

  it("daily chart stacks task, judge, planner", () => {
    const env = Fixture.spend();
    const c = chartOf(env, "spend");
    render(<Spend env={env} />);
    const region = screen.getByRole("region", { name: "USD per day chart" });
    expect(slots(region)).toBe(c.days.length);
    for (let i = 0; i < 3; i++) expect(bars(region, i)).toHaveLength(c.days.filter((d) => d.vals[i]! > 0).length);
    const rows = summaryRows("USD per day");
    expect(rows.every((r) => r.length === 5)).toBe(true);
    expect(Math.round(rows.reduce((a, r) => a + Number(r[4]), 0) * 100) / 100).toBe(25.8);
    expect(within(screen.getByRole("list", { name: SpendText.ByRole })).getAllByRole("listitem").map((l) => l.textContent)).toEqual(["task $18.00", "judge $4.10", "planner $3.70"]);
    expect(screen.getByText("Task sessions are 70% of the cost; the highest day was 6 Jan at $6.60.")).toBeTruthy();
  });

  it("token chart", () => {
    const env = Fixture.spend();
    const c = chartOf(env, "spend", "token_chart");
    render(<Spend env={env} />);
    const region = screen.getByRole("region", { name: "Tokens per day chart" });
    expect(slots(region)).toBe(c.days.length);
    expect(bars(region, 0)).toHaveLength(c.days.filter((d) => d.vals[0]! > 0).length);
    expect(summaryRows("Tokens per day").reduce((a, r) => a + Number(r[4]), 0)).toBe(18163200);
    expect(region.querySelector(".recharts-reference-dot text")?.textContent).toBe("4.6M");
  });

  it("limits and waste blocks", () => {
    render(<Spend env={Fixture.spend()} />);
    const lim = screen.getByRole("region", { name: SpendText.Limits });
    expect(within(lim).getByText(/No usage reading yet/)).toBeTruthy();
    expect(within(lim).getByText("92% no new tasks")).toBeTruthy();
    expect(within(lim).getByText("95% no new tasks · 95% full stop")).toBeTruthy();
    expect(within(screen.getByRole("region", { name: SpendText.Waste })).getByText(SpendText.NoWaste)).toBeTruthy();
  });

  it("pending cost note", () => {
    const env = Fixture.spend();
    (env.derived.spend as { pending: boolean }).pending = true;
    render(<Spend env={env} />);
    expect(screen.getByText(SpendText.Calculating(false))).toBeTruthy();
    expect(screen.queryByRole("region", { name: "USD per day chart" })).toBeNull();
    expect((env.page.SpendPg as SpendPage).usd).toBeGreaterThan(0);
  });
});

describe("Changelog screen", () => {
  const Changelog = screens[InsightsKind.Changelog]!;

  it("groups with entries", () => {
    render(<Changelog env={Fixture.changelog()} />);
    const t = screen.getByRole("table", { name: ChangeText.Table });
    const heads = within(t).getAllByRole("rowheader").map((h) => h.textContent);
    expect(heads[0]).toBe(`Yesterday ${ChangeText.GroupN(1, "$1.75")}`);
    expect(heads).toHaveLength(6);
    const row = within(t).getAllByRole("row")[2]!;
    expect([...row.children].map((c) => c.textContent)).toEqual(["10:57", "T-106" + ChangeText.Investigate, ChangeText.TitleOn("box-b"), "G-002", "demo-app", "#16", "$1.75"]);
  });

  it("goal filter", () => {
    render(<Changelog env={Fixture.changelogGoal()} />);
    const all = screen.getByRole("link", { name: ChangeText.AllGoals });
    expect([all.getAttribute("href"), all.getAttribute("aria-current")]).toEqual(["/changelog?group=goal", "true"]);
    expect(screen.getByRole("link", { name: "G-002 3" }).getAttribute("href")).toBe("/changelog?goal=G-002&group=goal");
    expect(screen.getByRole("link", { name: ChangeText.ByGoal }).getAttribute("aria-current")).toBe("true");
  });

  it("show more", () => {
    const env = Fixture.changelog();
    Object.assign(env.derived.changelog as object, { more_href: "/changelog?limit=100", more_n: 4 });
    render(<Changelog env={env} />);
    expect(screen.getByRole("link", { name: ChangeText.More(4) }).getAttribute("href")).toBe("/changelog?limit=100");
    expect(screen.getByText(ChangeText.Shown(6, 6))).toBeTruthy();
  });

  it("per-day spark", () => {
    render(<Changelog env={Fixture.changelog()} />);
    const label = "Merged PRs per day, last 30 days, rising";
    expect(screen.getByRole("img", { name: label })).toBeTruthy();
    const t = screen.getByRole("table", { name: label });
    const vals = within(t).getAllByRole("row").map((r) => Number(r.children[1]!.textContent));
    expect([vals.length, vals.reduce((a, b) => a + b, 0)]).toEqual([30, 6]);
  });
});
