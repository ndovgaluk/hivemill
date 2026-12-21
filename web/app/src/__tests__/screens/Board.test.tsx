import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { BoardText as T } from "../../screens/overview/text.ts";
import { OverviewKind, type BoardDerived } from "../../screens/overview/types.ts";
import { Fixture } from "./fixtures.ts";

const Board = screens[OverviewKind.Board]!;

describe("Board screen", () => {
  it("columns in order with counts, and the board sentence", () => {
    render(<Board env={Fixture.board()} />);
    const lanes = within(screen.getByRole("region", { name: T.Board })).getAllByRole("heading", { level: 2 });
    expect(lanes.map((h) => h.textContent)).toEqual(["Working 1", "In CI 1", "To merge 1", "Held for you 1", "Done today 1"]);
    expect(screen.getByText("4 open tasks. 2 things wait for you. 1 is in trouble.")).toBeTruthy();
    expect(screen.getByRole("link", { name: T.ShowAll }).getAttribute("href")).toBe("/board?view=all");
  });

  it("cards fold by cause, five per group, then a more link", () => {
    const env = Fixture.board();
    const x = env.derived.board as BoardDerived;
    const g = x.columns[0]!.groups[0]!;
    const card = g.cards[0]!;
    g.cards = Array.from({ length: 5 }, (_, i) => ({ ...card, key: `k${i}`, task: `T-${i}` }));
    g.more = [{ ...card, key: "k5", task: "T-5" }];
    Object.assign(g, { count: 8, more_n: 3, listed: 6 });
    render(<Board env={env} />);
    const lane = screen.getByRole("region", { name: "Working 1" });
    expect(within(lane).getByText(T.More(3))).toBeTruthy();
    expect(within(lane).getByText(T.FirstListed(6))).toBeTruthy();
    expect(within(lane).getAllByRole("listitem")).toHaveLength(6);
  });

  it("the done lane says what finished today", () => {
    render(<Board env={Fixture.board()} />);
    expect(screen.getByText("1 failed, not re-filed.")).toBeTruthy();
  });

  it("the side panel opens for the selected task with its state and links", () => {
    render(<Board env={Fixture.boardPanel()} />);
    const panel = screen.getByRole("complementary", { name: T.TaskLabel("T-4") });
    expect(within(panel).getByText(T.CurrentPhase)).toBeTruthy();
    expect(within(panel).getByRole("link", { name: T.Investigate }).getAttribute("href")).toBe("/task?k=box-a%2FT-4&view=investigate");
    expect(within(panel).getByRole("link", { name: T.Close }).getAttribute("href")).toBe("/board#c-box-a/T-4");
    const on = screen.getAllByRole("link").find((a) => a.getAttribute("aria-current") === "true")!;
    expect(on.textContent).toBe("T-4");
  });

  it("view all shows every stage and offers to fold the empty ones", () => {
    render(<Board env={Fixture.boardAll()} />);
    const lanes = within(screen.getByRole("region", { name: T.Board })).getAllByRole("heading", { level: 2 });
    expect(lanes.map((h) => h.textContent?.split(" ")[0])).toContain("Queued");
    expect(screen.getByRole("link", { name: T.FoldEmpty }).getAttribute("href")).toBe("/board");
    expect(screen.queryByText(T.EmptyStages(1))).toBeNull();
  });
});
