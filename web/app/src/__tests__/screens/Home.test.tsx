import { render, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { screens } from "../../screens/registry.ts";
import { HomeText as T } from "../../screens/overview/text.ts";
import { OverviewKind, OverviewPage, type HomePage } from "../../screens/overview/types.ts";
import { Fixture } from "./fixtures.ts";

const Home = screens[OverviewKind.Now]!;
const home = (env: ReturnType<typeof Fixture.home>) => env.page[OverviewPage.Home] as HomePage;

describe("Home screen", () => {
  it("tabs look, activity and results switch by link, the current one marked", () => {
    const { unmount } = render(<Home env={Fixture.home()} />);
    const tabs = within(screen.getByRole("navigation", { name: T.Sections })).getAllByRole("link");
    expect(tabs.map((a) => [a.textContent, a.getAttribute("href"), a.getAttribute("aria-current")])).toEqual([
      ["Worth a look2", "/#home-sections", "true"],
      ["Activity3", "/?tab=activity#home-sections", null],
      ["Results0", "/?tab=results#home-sections", null],
    ]);
    expect(screen.getByRole("heading", { name: T.Look })).toBeTruthy();
    unmount();
    render(<Home env={Fixture.homeAct()} />);
    expect(screen.getByRole("table", { name: T.Running })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: T.Look })).toBeNull();
  });

  it("the head carries the lead sentence and the counters", () => {
    render(<Home env={Fixture.home()} />);
    const head = screen.getByRole("region", { name: T.Summary });
    expect(head.textContent).toContain("2 things wait for you, and 3 runs are in progress.");
    expect(within(head).getByText(T.HeadCounts.Held).nextElementSibling?.textContent).toBe("1");
  });

  it("inbox rows show the question, the held reason and their links; signed in, an option is an enabled answer button", () => {
    const env = Fixture.home();
    const h = home(env);
    h.Signed = true;
    const q = h.Inbox!.find((r) => r.kind === "question")!;
    q.Open = true;
    q.Preview = "Ship with the old…";
    q.Options = [{ Label: "yes", Answer: "yes" }];
    render(<Home env={env} />);
    const inbox = screen.getByRole("region", { name: T.NeedsYou });
    expect(within(inbox).getByText("Ship with the old…")).toBeTruthy();
    expect(within(inbox).getByText(T.FullQuestion)).toBeTruthy();
    expect(within(inbox).getByText(T.HeldWhy("tier T3 is above T2; the owner merges"))).toBeTruthy();
    expect((within(inbox).getByRole("button", { name: T.AnswerOption("yes") }) as HTMLButtonElement).disabled).toBe(false);
    expect(within(inbox).getAllByRole("link", { name: T.Prompts })[0]!.getAttribute("href")).toBe("/task?k=box-a%2FT-4&view=history#steps");
    expect(within(inbox).getByRole("link", { name: T.OpenPR("#7") }).getAttribute("href")).toBe("https://github.com/zz-test/www/pull/7");
  });

  it("agents block: boss and planner state in their tone", () => {
    render(<Home env={Fixture.home()} />);
    const work = screen.getByRole("region", { name: T.CurrentWork("") });
    expect(within(work).getByText("Not running").className).toContain("amber");
    expect(within(work).getByText("On").className).toContain("green");
  });

  it("usage meters show value, word and text", () => {
    const env = Fixture.home();
    const m = home(env).Usage![0]!;
    Object.assign(m, { Has: true, Value: 40, Aria: "5-hour usage 40%", Text: "40%", Word: "OK", Tone: "ok" });
    render(<Home env={env} />);
    const meter = screen.getByRole("meter", { name: "5-hour usage 40%" }) as HTMLMeterElement;
    expect([meter.value, meter.high]).toEqual([40, 92]);
    expect(meter.parentElement?.textContent).toContain("40% · OK");
  });

  it("shipped block with week and today counts", () => {
    render(<Home env={Fixture.homeResults()} />);
    const s = screen.getByRole("region", { name: T.Shipped("") });
    expect(within(s).getByText(T.MergedWeek).nextElementSibling?.textContent).toBe("0");
    expect(within(s).getByText(T.Today(0))).toBeTruthy();
    expect(within(s).getByRole("img", { name: "Merged per day, last 7 days, flat" })).toBeTruthy();
  });

  it("an empty inbox says nothing needs you", () => {
    const env = Fixture.home();
    home(env).Inbox = [];
    env.derived.home = { ...(env.derived.home as object), inbox: [] };
    render(<Home env={env} />);
    expect(screen.getByText(T.InboxEmpty)).toBeTruthy();
  });
});
